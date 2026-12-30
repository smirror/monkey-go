package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func evalPropagation(node *ast.PropagateExpression, env *object.Environment) object.Object {
	if !node.Checked {
		return newError("failure propagation requires static checking")
	}
	value := eval(node.Operand, env)
	if isEvaluationExit(value) {
		return value
	}
	return ApplyPropagation(value)
}

// ApplyPropagation preserves the original failure tag on an early return.
func ApplyPropagation(value object.Object) object.Object {
	switch tagged := value.(type) {
	case *object.Option:
		payload, ok := tagged.Get()
		return propagatedPayload(value, payload, ok)
	case *object.Result:
		payload, ok := tagged.Get()
		return propagatedPayload(value, payload, ok)
	default:
		return newError("failure propagation requires OPTION or RESULT")
	}
}

func propagatedPayload(original, payload object.Object, success bool) object.Object {
	if success {
		return payload
	}
	return &object.ReturnValue{Value: original}
}
