package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
	"monkey-go/src/object"
)

// Record fields retain their own values and calling conventions. Intrinsics
// are only resolved on non-record receivers, never through the environment.
func evalMemberCall(node *ast.CallExpression, field *ast.FieldExpression, env *object.Environment) object.Object {
	if field.AssociatedOwner!=""{return evalResolvedCall(node,evalAssociated(field,env),env)}
	if target:=uncheckedNumericParse(field,env);target!=nil{return evalNumericParse(target,node.Arguments,env)}
	if tag:=uncheckedTaggedMember(field,env);tag!="" {return evalTagConstructor(tag,node.Arguments,env)}
	receiver := eval(field.Left, env)
	if isEvaluationExit(receiver) {
		return receiver
	}
	if node.ResolvedMethod != "" {
		return evalUserMethod(node, receiver, env)
	}
	if node.ConstrainedMethod {
		return evalConstrainedMethod(node,field,receiver,env)
	}
	if record, ok := receiver.(*object.Record); ok {
		function, present := record.Get(field.Name.Literal)
		if !present {
			return withErrorSpan(newError("unknown field %s", field.Name.Literal), field.Span())
		}
		return evalResolvedCall(node, function, env)
	}
	op, ok := methods.Operation(field.Name.Literal)
	if !ok {
		return withErrorSpan(newError("unknown method %s on %s", field.Name.Literal, receiver.Type()), field.Span())
	}
	return evalIntrinsicMember(node,op,receiver,env)
}

func evalIntrinsicMember(node *ast.CallExpression,op string,receiver object.Object,env *object.Environment)object.Object{
	if methods.DenseNumeric(op){return evalDenseNumericMember(node,op,receiver,env)}
	function, ok := builtins[op]
	if !ok {
		return newError("unimplemented method %s", op)
	}
	args := evalArguments(node.Arguments, nil, env)
	if len(args) == 1 && isEvaluationExit(args[0]) {
		return args[0]
	}
	value:=function.Fn(append([]object.Object{receiver}, args...)...)
	if op=="reshape"||op=="broadcast_to"{return normalizeSequenceCallResult(node,value)}
	return value
}
