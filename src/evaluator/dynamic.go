package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func evalDynamicExpression(node *ast.DynamicExpression, env *object.Environment) object.Object {
	value := eval(node.Value, env)
	if isEvaluationExit(value) {
		return value
	}
	if node.Target.Kind() != types.Dynamic {
		return ApplySequence("widen", node.Target, []object.Object{value})
	}
	packed, ok := object.PackDynamicValue(node.Target.DynamicContract(), node.Source, value)
	if !ok {
		return newError("invalid checked dynamic interface value")
	}
	return packed
}

func evalDynamicMethod(node callSite, field *ast.FieldExpression, packed *object.DynamicValue, env *object.Environment) object.Object {
	required, ok := packed.Contract().Method(field.Name.Literal)
	if !ok {
		return newError("method not in dynamic interface contract")
	}
	if types.IntrinsicReceiver(packed.Layout()) {
		return evalIntrinsicMember(node, field.Name.Literal, packed.Value(), env)
	}
	fn, ok := env.LookupNominalMethod(packed.Value(), field.Name.Literal)
	if !ok {
		return newError("checked dynamic method is not available")
	}
	signature := types.BindReceiverOnly(fn.Signature, packed.Layout())
	if !types.MatchesBoundMethod(signature, required, packed.Layout()) {
		return newError("invalid checked dynamic method signature")
	}
	call := node
	copyNode := *node.CallExpression
	call.CallExpression = &copyNode
	call.CheckedSignature = signature
	return applyUserMethod(call, packed.Value(), fn, env)
}
