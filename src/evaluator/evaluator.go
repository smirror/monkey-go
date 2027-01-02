package evaluator

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

var (
	// NULL is deprecated: source evaluation returns UNIT instead.
	NULL  = &object.Null{}
	UNIT  = &object.Unit{}
	TRUE  = &object.Boolean{Value: true}
	FALSE = &object.Boolean{Value: false}
)

// Eval is an evaluation boundary: loop control cannot escape to its caller.
func Eval(node ast.Node, env *object.Environment) object.Object {
	value := eval(node, env)
	if control, ok := value.(*loopControl); ok {
		return control.boundaryError()
	}
	return value
}

func eval(node ast.Node, env *object.Environment) object.Object {
	value := evalNode(node, env)
	if !isError(value) || node == nil {
		return value
	}
	return withErrorSpan(value, errorSpan(node))
}

func evalNode(node ast.Node, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.Program:
		return evalProgram(node, env)
	case ast.Statement:
		return evalStatement(node, env)
	case ast.Expression:
		return evalExpression(node, env)
	}
	return nil
}

func applyFunction(fn object.Object, args []object.Object) object.Object {
	return applyCallable(fn, args, false)
}

func applyCallable(fn object.Object, args []object.Object, deferBody bool) object.Object {
	switch fn := fn.(type) {

	case *object.Function:
		if fn.Signature.Kind() == types.Quantified {
			return newError("generic callable requires a checked concrete specialization")
		}
		if len(args) != len(fn.Parameters) {
			return newError("wrong number of arguments. got=%d, want=%d", len(args), len(fn.Parameters))
		}
		extendedEnv := extendFunctionEnv(fn, args)
		extendedEnv.InDeferBody = deferBody
		evaluated := Eval(fn.Body, extendedEnv)
		return unwrapReturnValue(evaluated)

	case *object.Builtin:
		return fn.Fn(args...)

	default:
		return newError("not a function: %s", fn.Type())
	}
}

func unwrapReturnValue(obj object.Object) object.Object {
	if returnValue, ok := obj.(*object.ReturnValue); ok {
		return returnValue.Value
	}

	return obj
}

func extendFunctionEnv(
	fn *object.Function,
	args []object.Object,
) *object.Environment {
	env := object.NewEnclosedEnvironment(fn.Env)

	for paramIdx, param := range fn.Parameters {
		env.DeclareSymbol(param.Symbol(), args[paramIdx], param.Mutable)
	}

	return env
}

func evalBangOperatorExpression(right object.Object) object.Object {
	return nativeBoolToBooleanObject(!isTruthy(right))
}

func nativeBoolToBooleanObject(input bool) object.Object {
	if input {
		return TRUE
	}
	return FALSE
}

func evalProgram(program *ast.Program, env *object.Environment) object.Object {
	return unwrapReturnValue(evalStatements(program.Statements, env, programScope))
}

type statementScope uint8

const (
	programScope statementScope = iota
	valueBlock
	effectBlock
)

func evalBlockStatement(block *ast.BlockStatement, env *object.Environment, scope statementScope) object.Object {
	result := evalStatements(block.Statements, env, scope)
	if result == nil {
		return UNIT
	}
	return result
}

func evalStatements(nodes []ast.Statement, env *object.Environment, scope statementScope) object.Object {
	var pending deferredCalls
	var result object.Object
	for len(nodes) > 0 {
		result, nodes = evalNextStatement(nodes, env, scope, &pending)
		if isEvaluationExit(result) {
			break
		}
	}
	return pending.unwind(result, env)
}

func evalNextStatement(nodes []ast.Statement, env *object.Environment, scope statementScope, pending *deferredCalls) (object.Object, []ast.Statement) {
	if size := functionGroupSize(nodes[0]); size > 0 {
		return declareFunctionGroup(nodes[:size], env), nodes[size:]
	}
	stmt, rest := nodes[0], nodes[1:]
	expr, ok := stmt.(*ast.ExpressionStatement)
	deferred := ok && expr.Deferred
	if deferred && scope != programScope {
		return pending.register(expr, env), rest
	}
	result := eval(stmt, env)
	discarded := len(rest) > 0 || scope == effectBlock
	if env.InDeferBody && discarded {
		result = checkDeferDiscard(stmt, result)
	}
	return result, rest
}

func functionGroupSize(stmt ast.Statement) int {
	if declaration, ok := stmt.(*ast.LetStatement); ok {
		return declaration.FunctionGroupSize
	}
	return 0
}

// Only checked runs of immutable function literals reach here. Install all
// the function objects before capturing, including in nested local scopes.
func declareFunctionGroup(nodes []ast.Statement, env *object.Environment) object.Object {
	functions := make([]*object.Function, len(nodes))
	for i, stmt := range nodes {
		n := stmt.(*ast.LetStatement)
		fn := n.Value.(*ast.FunctionLiteral)
		functions[i] = &object.Function{Parameters: fn.Parameters, Body: fn.Body, Signature: fn.CheckedSignature}
		env.DeclareResolvedSymbol(n.Name.Symbol(), functions[i], false, n.ResolvedBinding)
	}
	for i, stmt := range nodes {
		fn := stmt.(*ast.LetStatement).Value.(*ast.FunctionLiteral)
		functions[i].Env = env.CaptureFunction(fn.LocalCaptures)
	}
	return functions[len(functions)-1]
}

func evalPrefixExpression(operator string, right object.Object) object.Object {
	if value, ok := right.(object.DefinedValue); ok {
		if operator != "-" && operator != "~" {
			return newError("unknown operator: %s%s", operator, value.DefinedType().DefinedName())
		}
		return wrapDefinedResult(value, evalPrefixExpression(operator, value.BaseValue()))
	}
	switch operator {
	case "~":
		return complement(right)
	case "!":
		return evalBangOperatorExpression(right)
	case "-":
		return evalMinusPrefixOperatorExpression(right)
	default:
		return newError("unknown operator: %s%s", operator, right.Type())
	}
}

func evalMinusPrefixOperatorExpression(right object.Object) object.Object {
	switch value := right.(type) {
	case *object.Integer:
		return evalIntegerNegate(value.Value)
	case *object.Float:
		return finiteFloat(-value.Value)
	case *object.FixedInteger, *object.Float32:
		return evalFixedNegation(right)
	default:
		return newError("unknown operator: -%s", right.Type())
	}
}

func evalInfixExpression(operator string, left, right object.Object) object.Object {
	if operator == "==" || operator == "!=" {
		return evalEqualityExpression(operator, left, right)
	}
	lhs, leftInt := left.(*object.Integer)
	rhs, rightInt := right.(*object.Integer)
	if leftInt && rightInt && !token.IsBitwise(operator) {
		return ApplyIntegerBinary(operator, lhs.Value, rhs.Value)
	}
	if l, ok := left.(object.DefinedValue); ok {
		r, ok := right.(object.DefinedValue)
		if !ok || l.DefinedType().ID() != r.DefinedType().ID() {
			return newError("defined scalar operands require the same type")
		}
		return wrapDefinedResult(l, evalInfixExpression(operator, l.BaseValue(), r.BaseValue()))
	}
	if _, ok := right.(object.DefinedValue); ok {
		return newError("defined scalar operands require the same type")
	}
	if token.IsBitwise(operator) {
		return bitwise(operator, left, right)
	}
	if fixedOperand(left) || fixedOperand(right) {
		return evalFixedBinary(operator, left, right)
	}
	if usesFloatArithmetic(left, right) {
		return evalFloatInfixExpression(operator, left, right)
	}
	return evalNonEqualityInfixExpression(operator, left, right)
}

func evalNonEqualityInfixExpression(operator string, left, right object.Object) object.Object {
	if left.Type() != right.Type() {
		return newError("type mismatch: %s %s %s", left.Type(), operator, right.Type())
	}
	switch left.Type() {
	case object.INTEGER_OBJ:
		return ApplyIntegerBinary(operator, left.(*object.Integer).Value, right.(*object.Integer).Value)
	case object.STRING_OBJ:
		return evalStringInfixExpression(operator, left, right)
	default:
		return newError("unknown operator: %s %s %s", left.Type(), operator, right.Type())
	}
}

// ApplyIntegerBinary shares checked i64 arithmetic and comparisons with
// backends that already have scalar operands. Bitwise operations use bitwise.
func ApplyIntegerBinary(operator string, leftVal, rightVal int64) object.Object {
	switch operator {
	case "+":
		return evalIntegerAdd(leftVal, rightVal)
	case "-":
		return evalIntegerSubtract(leftVal, rightVal)
	case "*":
		return evalIntegerMultiply(leftVal, rightVal)
	case "/":
		return evalIntegerDivide(leftVal, rightVal)
	case "%":
		return evalIntegerModulo(leftVal, rightVal)
	case "==":
		return nativeBoolToBooleanObject(leftVal == rightVal)
	case "!=":
		return nativeBoolToBooleanObject(leftVal != rightVal)
	default:
		return evalIntegerComparison(operator, leftVal, rightVal)
	}
}

func evalIntegerComparison(operator string, left, right int64) object.Object {
	switch operator {
	case "<":
		return nativeBoolToBooleanObject(left < right)
	case ">":
		return nativeBoolToBooleanObject(left > right)
	case "<=":
		return nativeBoolToBooleanObject(left <= right)
	case ">=":
		return nativeBoolToBooleanObject(left >= right)
	default:
		return newError("unknown operator: %s %s %s", object.INTEGER_OBJ, operator, object.INTEGER_OBJ)
	}
}

func evalIfExpression(ie *ast.IfExpression, env *object.Environment) object.Object {
	condition := eval(ie.Condition, env)
	if isEvaluationExit(condition) {
		return condition
	}

	if ie.Alternative == nil {
		return evalIfWithoutElse(ie.Consequence, condition, env)
	}
	if isTruthy(condition) {
		return eval(ie.Consequence, env)
	}
	return eval(ie.Alternative, env)
}

// An if without else is effect-only: discard ordinary branch values while
// preserving all control-flow exits (return, break, continue, diagnostics).
func evalIfWithoutElse(body *ast.BlockStatement, condition object.Object, env *object.Environment) object.Object {
	if isTruthy(condition) {
		result := evalBlockStatement(body, env, effectBlock)
		if isEvaluationExit(result) {
			return result
		}
	}
	return UNIT
}

func evalInfixExpressionNode(node *ast.InfixExpression, env *object.Environment) object.Object {
	switch {
	case node.Operator == token.ASSIGN:
		return evalAssignmentExpression(node, env)
	case token.CompoundOperator(node.Operator) != "":
		return evalCompoundAssignment(node, env)
	case token.IsLogical(node.Operator):
		return evalLogicalExpression(node.Operator, node.Left, node.Right, env)
	default:
		return evalBinaryOperands(node, env)
	}
}

func evalBinaryOperands(node *ast.InfixExpression, env *object.Environment) object.Object {
	left := eval(node.Left, env)
	if isEvaluationExit(left) {
		return left
	}

	// A literal has no effects and cannot escape through a scalar operation.
	if literal, ok := node.Right.(*ast.IntegerLiteral); ok {
		if n, ok := left.(*object.Integer); ok && !token.IsBitwise(node.Operator) {
			return ApplyIntegerBinary(node.Operator, n.Value, literal.Value)
		}
	}
	right := eval(node.Right, env)
	if isEvaluationExit(right) {
		return right
	}

	return evalInfixExpression(node.Operator, left, right)
}

func evalAssignmentExpression(node *ast.InfixExpression, env *object.Environment) object.Object {
	path := ast.AssignmentPathOf(node.Left)
	if len(path.Steps) != 0 {
		return evalPathAssignment(node, path, env)
	}
	binding, failure := resolveAssignment(node.Left, env)
	if failure != nil {
		return failure
	}
	val := eval(node.Right, env)
	if isEvaluationExit(val) {
		return val
	}
	return binding.Set(val)
}

func assignmentIdentifier(expression ast.Expression) (*ast.Identifier, bool) {
	for {
		expansion, ok := expression.(*ast.MacroExpansion)
		if !ok {
			identifier, found := expression.(*ast.Identifier)
			return identifier, found
		}
		if len(expansion.Body.Statements) != 1 {
			return nil, false
		}
		statement, ok := expansion.Body.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			return nil, false
		}
		expression = statement.Expression
	}
}

func evalLogicalExpression(operator string, left, right ast.Expression, env *object.Environment) object.Object {
	leftVal := eval(left, env)
	if isEvaluationExit(leftVal) {
		return leftVal
	}

	switch operator {
	case token.AND:
		if !isTruthy(leftVal) {
			return FALSE
		}
	case token.OR:
		if isTruthy(leftVal) {
			return TRUE
		}
	default:
		return newError("unknown operator: %s", operator)
	}

	rightVal := eval(right, env)
	if isEvaluationExit(rightVal) {
		return rightVal
	}
	return nativeBoolToBooleanObject(isTruthy(rightVal))
}

func isTruthy(obj object.Object) bool {
	switch value := obj.(type) {
	case *object.Boolean:
		return value.Value
	case *object.Unit, *object.Null:
		return false
	default:
		return true
	}
}

func newError(format string, a ...any) *object.Error {
	return &object.Error{Kind: diagnostic.Runtime, Message: fmt.Sprintf(format, a...)}
}

func isError(obj object.Object) bool {
	if obj != nil {
		return obj.Type() == object.ERROR_OBJ
	}
	return false
}

func evalIdentifier(
	node *ast.Identifier,
	env *object.Environment,
) object.Object {
	if node.ModuleImport {
		return lookupBuiltin("import", env)
	}
	if val, ok := env.GetSymbol(node.Symbol()); ok {
		return forceBinding(val)
	}
	if node.Value == "import" {
		return newError(ast.ImportMigration)
	}
	return lookupBuiltin(node.Value, env)
}

func lookupBuiltin(name string, env *object.Environment) object.Object {
	if builtin, ok := env.LookupBuiltin(name); ok {
		return builtin
	}
	if _, ok := slices.BinarySearch(registeredNames(), name); ok {
		if builtin, ok := builtins[name]; ok {
			return builtin
		}
	}
	return newError("identifier not found: %s", name)
}

func evalExpressions(
	exp []ast.Expression,
	env *object.Environment,
) []object.Object {
	return evalArguments(exp, nil, env)
}

func evalStringInfixExpression(
	operator string,
	left, right object.Object,
) object.Object {
	if operator != "+" {
		return newError("unknown operator: %s %s %s",
			left.Type(), operator, right.Type())
	}

	leftVal := left.(*object.String).Value
	rightVal := right.(*object.String).Value
	return &object.String{Value: leftVal + rightVal}
}

func evalIndexExpression(left, index object.Object) object.Object {
	return builtin.Index(left, index)
}

func evalHashMapLiteral(
	node *ast.HashMapLiteral,
	env *object.Environment,
) object.Object {
	pairs := make(map[object.HashKey]object.HashPair)

	for _, pair := range node.Pairs {
		keyNode, valueNode := pair.Key, pair.Value
		key := eval(keyNode, env)
		if isEvaluationExit(key) {
			return key
		}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return withErrorSpan(newError("unusable as hash key: %s", key.Type()), keyNode.Span())
		}

		value := eval(valueNode, env)
		if isEvaluationExit(value) {
			return value
		}

		hashed := hashKey.HashKey()
		pairs[hashed] = object.HashPair{Key: key, Value: value}
	}

	return &object.HashMap{Pairs: pairs}
}
