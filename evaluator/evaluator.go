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

func Eval(node ast.Node, env *object.Environment) object.Object {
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
	case *ast.BlockStatement:
		return evalBlockStatement(node, env)
	case *ast.ForInStatement:
		return evalForInStatement(node, env)
	case *ast.ExpressionStatement:
		return Eval(node.Expression, env)
	case *ast.ReturnStatement:
		return evalReturnStatement(node, env)
	case *ast.LetStatement:
		return evalLetStatement(node, env)
	}
	return evalExpressionNode(node, env)
}

func evalExpressionNode(node ast.Node, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.PrefixExpression:
		return evalPrefixExpressionNode(node, env)
	case *ast.InfixExpression:
		return evalInfixExpressionNode(node, env)
	case *ast.IfExpression:
		return evalIfExpression(node, env)
	case *ast.Identifier:
		return evalIdentifier(node, env)
	case *ast.CallExpression:
		return evalCallExpression(node, env)
	case *ast.MacroExpansion:
		return evalMacroExpansion(node, env)
	case *ast.IndexExpression:
		return evalIndexExpressionNode(node, env)
	}
	return evalLiteralNode(node, env)
}

func evalLiteralNode(node ast.Node, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.Boolean:
		return nativeBoolToBooleanObject(node.Value)
	case *ast.StringLiteral:
		return &object.String{Value: node.Value}
	case *ast.FunctionLiteral:
		return &object.Function{Parameters: node.Parameters, Env: env, Body: node.Body}
	case *ast.MacroLiteral:
		return newError("macro literals are only supported in top-level declarations")
	case *ast.ArrayLiteral:
		return evalArrayLiteral(node, env)
	case *ast.HashMapLiteral:
		return evalHashMapLiteral(node, env)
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
		env.Set(param.Value, args[paramIdx])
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
		result = Eval(stmt, env)

		switch rt := result.(type) {
		case *object.ReturnValue:
			return rt.Value
		case *object.Error:
			return rt
		}
	}

	return result
}

func evalBlockStatement(block *ast.BlockStatement, env *object.Environment) object.Object {
	var result object.Object

	for _, stmt := range block.Statements {
		result = Eval(stmt, env)

		if result != nil {
			rt := result.Type()
			if rt == object.RETURN_VALUE_OBJ || rt == object.ERROR_OBJ {
				return result
			}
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
	if right.Type() != object.INTEGER_OBJ {
		return newError("unknown operator: -%s", right.Type())
	}

	return evalIntegerNegate(right.(*object.Integer).Value)
}

func evalInfixExpression(operator string, left, right object.Object) object.Object {
	switch {
	case operator == "==":
		return nativeBoolToBooleanObject(objectsEqual(left, right))
	case operator == "!=":
		return nativeBoolToBooleanObject(!objectsEqual(left, right))
	case left.Type() == object.INTEGER_OBJ && right.Type() == object.INTEGER_OBJ:
		return evalIntegerInfixExpression(operator, left, right)
	case left.Type() == object.STRING_OBJ && right.Type() == object.STRING_OBJ:
		return evalStringInfixExpression(operator, left, right)
	case left.Type() != right.Type():
		return newError("type mismatch: %s %s %s", left.Type(), operator, right.Type())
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
	condition := Eval(ie.Condition, env)
	if isEvaluationExit(condition) {
		return condition
	}

	if isTruthy(condition) {
		return Eval(ie.Consequence, env)
	}
	if ie.Alternative != nil {
		return Eval(ie.Alternative, env)
	}
	return NULL
}

func evalInfixExpressionNode(node *ast.InfixExpression, env *object.Environment) object.Object {
	// 代入式を個別に処理
	if node.Operator == token.ASSIGN {
		return evalAssignmentExpression(node, env)
	}

	if node.Operator == token.AND || node.Operator == token.OR {
		return evalLogicalExpression(node.Operator, node.Left, node.Right, env)
	}

	left := Eval(node.Left, env)
	if isEvaluationExit(left) {
		return left
	}

	right := Eval(node.Right, env)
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

	val := Eval(node.Right, env)
	if isEvaluationExit(val) {
		return val
	}

	if _, ok := env.Reassign(ident.Value, val); !ok {
		return withErrorSpan(newError("identifier not found: "+ident.Value), ident.Span())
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
	leftVal := Eval(left, env)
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

	rightVal := Eval(right, env)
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
	if val, ok := env.Get(node.Value); ok {
		return val
	}

	if builtin, ok := builtins[node.Value]; ok {
		return builtin
	}

	return newError("identifier not found: " + node.Value)
}

func evalExpressions(
	exp []ast.Expression,
	env *object.Environment,
) []object.Object {
	var result []object.Object

	for _, e := range exp {
		evaluated := Eval(e, env)
		if isEvaluationExit(evaluated) {
			return []object.Object{evaluated}
		}
		result = append(result, evaluated)
	}
	return result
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
	max := int64(len(arrayObject.Elements) - 1)

	if idx < 0 || idx > max {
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
		key := Eval(keyNode, env)
		if isEvaluationExit(key) {
			return key
		}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return withErrorSpan(newError("unusable as hash key: %s", key.Type()), keyNode.Span())
		}

		value := Eval(valueNode, env)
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
