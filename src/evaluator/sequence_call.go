package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/methods"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func evalSequenceMember(node *ast.CallExpression, op string, receiver object.Object, env *object.Environment) object.Object {
	args := evalArguments(node.Arguments, nil, env)
	if len(args) == 1 && isEvaluationExit(args[0]) {
		return args[0]
	}
	var target *types.Type
	if node.CheckedSignature.Kind() == types.Function {
		target = node.CheckedSignature.Arguments()[0]
	}
	return ApplySequence(op, target, append([]object.Object{receiver}, args...))
}

// ApplySequence uses evaluated values and the checked destination, including
// the numeric element type of empty inputs. It never evaluates Monkey syntax.
func ApplySequence(op string, target *types.Type, args []object.Object) object.Object {
	if methods.TypedSequence(op) {
		if len(args) != 2 {
			return newError("%s requires exactly one argument", op)
		}
		result := sequenceOperation(op, target, args)
		return normalizeSequenceResult(target, result)
	}
	if len(args) != 1 {
		return newError("invalid rank conversion arity")
	}
	switch op {
	case "zeros":
		return tensorZeros(args[0], target)
	case "narrow":
		return narrowTensor(args[0], target)
	case "widen":
		return widenSequenceValue(args[0], target)
	default:
		return newError("unknown sequence operation")
	}
}

func sequenceOperation(op string, target *types.Type, args []object.Object) object.Object {
	switch op {
	case "reshape":
		return builtin.TensorReshape(args...)
	case "broadcast_to":
		return builtin.TensorBroadcastTo(args...)
	}
	var element *types.Type
	if target.Kind() == types.Result {
		target = target.Arguments()[0]
	}
	if target != nil {
		element = target.Arguments()[0]
	}
	return denseArithmetic(op, args[0], args[1], element)
}
