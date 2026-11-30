package evaluator

import (
	"fmt"
	"monkey-go/ast"
	"monkey-go/diagnostic"
	"monkey-go/object"
	"monkey-go/token"
)

var (
	NULL  = &object.Null{}
	TRUE  = &object.Boolean{Value: true}
	FALSE = &object.Boolean{Value: false}
)

// Eval is an evaluation boundary: loop control cannot escape to its caller.
func Eval(node ast.Node, env *object.Environment) object.Object {
	value := eval(node, env)
	if control, ok := value.(*loopControl); ok {
		return withErrorSpan(newError("%s outside loop", control.keyword), control.span)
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
	switch fn := fn.(type) {

	case *object.Function:
		if len(args) != len(fn.Parameters) {
			return newError("wrong number of arguments. got=%d, want=%d", len(args), len(fn.Parameters))
		}
		extendedEnv := extendFunctionEnv(fn, args)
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
		env.SetSymbol(param.Symbol(), args[paramIdx])
	}

	return env
}

func evalBangOperatorExpression(right object.Object) object.Object {
	switch right {
	case TRUE:
		return FALSE
	case FALSE:
		return TRUE
	case NULL:
		return TRUE
	default:
		return FALSE
	}
}

func nativeBoolToBooleanObject(input bool) object.Object {
	if input {
		return TRUE
	}
	return FALSE
}

func evalProgram(program *ast.Program, env *object.Environment) object.Object {
	var result object.Object

	for _, stmt := range program.Statements {
		result = eval(stmt, env)

		switch rt := result.(type) {
		case *object.ReturnValue:
			return rt.Value
		case *object.Error:
			return rt
		case *loopControl:
			return rt
		}
	}

	return result
}

func evalBlockStatement(block *ast.BlockStatement, env *object.Environment) object.Object {
	var result object.Object

	for _, stmt := range block.Statements {
		result = eval(stmt, env)

		if isEvaluationExit(result) {
			return result
		}
	}

	if result == nil {
		return NULL
	}
	return result
}

func evalPrefixExpression(operator string, right object.Object) object.Object {
	switch operator {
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
	default:
		return newError("unknown operator: -%s", right.Type())
	}
}

func evalInfixExpression(operator string, left, right object.Object) object.Object {
	if usesFloatArithmetic(left, right) {
		return evalFloatInfixExpression(operator, left, right)
	}
	switch operator {
	case "==":
		return nativeBoolToBooleanObject(objectsEqual(left, right))
	case "!=":
		return nativeBoolToBooleanObject(!objectsEqual(left, right))
	default:
		return evalNonEqualityInfixExpression(operator, left, right)
	}
}

func evalNonEqualityInfixExpression(operator string, left, right object.Object) object.Object {
	if left.Type() != right.Type() {
		return newError("type mismatch: %s %s %s", left.Type(), operator, right.Type())
	}
	switch left.Type() {
	case object.INTEGER_OBJ:
		return evalIntegerInfixExpression(operator, left, right)
	case object.STRING_OBJ:
		return evalStringInfixExpression(operator, left, right)
	default:
		return newError("unknown operator: %s %s %s", left.Type(), operator, right.Type())
	}
}

func objectsEqual(left, right object.Object) bool {
	if left.Type() != right.Type() {
		return false
	}
	switch left := left.(type) {
	case *object.Integer:
		return left.Value == right.(*object.Integer).Value
	case *object.Boolean:
		return left.Value == right.(*object.Boolean).Value
	case *object.String:
		return left.Value == right.(*object.String).Value
	default:
		// Reference values and the legacy NULL singleton retain identity comparison.
		return left == right
	}
}

func evalIntegerInfixExpression(operator string, left, right object.Object) object.Object {
	leftVal := left.(*object.Integer).Value
	rightVal := right.(*object.Integer).Value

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

	if isTruthy(condition) {
		return eval(ie.Consequence, env)
	}
	if ie.Alternative != nil {
		return eval(ie.Alternative, env)
	}
	return NULL
}

func evalInfixExpressionNode(node *ast.InfixExpression, env *object.Environment) object.Object {
	switch node.Operator {
	case token.ASSIGN:
		return evalAssignmentExpression(node, env)
	case token.PLUS_ASSIGN, token.MINUS_ASSIGN, token.ASTERISK_ASSIGN, token.SLASH_ASSIGN:
		return evalCompoundAssignment(node, env)
	case token.AND, token.OR:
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

	right := eval(node.Right, env)
	if isEvaluationExit(right) {
		return right
	}

	return evalInfixExpression(node.Operator, left, right)
}

func evalAssignmentExpression(node *ast.InfixExpression, env *object.Environment) object.Object {
	ident, ok := assignmentIdentifier(node.Left)
	if !ok {
		return newError("left side of assignment must be an identifier")
	}

	val := eval(node.Right, env)
	if isEvaluationExit(val) {
		return val
	}

	if _, ok := env.ReassignSymbol(ident.Symbol(), val); !ok {
		return withErrorSpan(newError("identifier not found: %s", ident.Value), ident.Span())
	}
	return val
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
	switch obj {
	case NULL:
		return false
	case TRUE:
		return true
	case FALSE:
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
	if val, ok := env.GetSymbol(node.Symbol()); ok {
		return forceBinding(val)
	}

	return lookupBuiltin(node.Value, env)
}

func lookupBuiltin(name string, env *object.Environment) object.Object {
	if builtin, ok := env.LookupBuiltin(name); ok {
		return builtin
	}
	if builtin, ok := builtins[name]; ok {
		return builtin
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
	switch {
	case left.Type() == object.ARRAY_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalArrayIndexExpression(left, index)
	case left.Type() == object.HASHMAP_OBJ:
		return evalHashMapIndexExpression(left, index)
	default:
		return newError("index operator not supported: %s", left.Type())
	}
}

func evalArrayIndexExpression(array, index object.Object) object.Object {
	arrayObject := array.(*object.Array)
	idx := index.(*object.Integer).Value
	lastIndex := int64(len(arrayObject.Elements) - 1)

	if idx < 0 || idx > lastIndex {
		return NULL
	}

	return arrayObject.Elements[idx]
}

func evalHashMapLiteral(
	node *ast.HashMapLiteral,
	env *object.Environment,
) object.Object {
	pairs := make(map[object.HashKey]object.HashPair)

	for keyNode, valueNode := range node.Pairs {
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

func evalHashMapIndexExpression(hash, index object.Object) object.Object {
	hashObject := hash.(*object.HashMap)

	key, ok := index.(object.Hashable)
	if !ok {
		return newError("unusable as hash key: %s", index.Type())
	}

	pair, ok := hashObject.Pairs[key.HashKey()]
	if !ok {
		return NULL
	}

	return pair.Value
}
