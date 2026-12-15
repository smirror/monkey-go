package bytecode

import (
	"fmt"
	"monkey-go/src/methods"
	"monkey-go/src/types"
	"slices"
)

// Low byte selects the operation. The remaining bits index the destination
// descriptor, including the element type for empty numeric sequences.
var sequenceOps = []string{
	"zeros", "narrow", "widen", "reshape", "broadcast_to",
	"dense_sum", "dense_min", "dense_max", "dense_add", "dense_sub", "dense_mul", "dense_div", "dense_matmul",
}

func SequenceOperand(op string, index uint32) (uint32, bool) {
	action := slices.Index(sequenceOps, op)
	if action < 0 || index >= MaxSlots {
		return 0, false
	}
	return index<<8 | uint32(action), true
}

func (p *Program) SequenceOperation(arg uint32) (string, *types.Type, error) {
	action, index := arg&255, arg>>8
	if int(action) >= len(sequenceOps) || int(index) >= len(p.TypeTargets) {
		return "", nil, fmt.Errorf("invalid sequence operand")
	}
	op, target := sequenceOps[action], p.TypeTargets[index]
	if !validSequenceTarget(op, target) {
		return "", nil, fmt.Errorf("invalid sequence target for %s", op)
	}
	return op, target, nil
}

func validSequenceTarget(op string, target *types.Type) bool {
	switch op {
	case "widen":
		return containsDynamicTensor(target)
	case "narrow":
		_, known := target.SequenceRank()
		return known
	case "zeros", "dense_sum":
		return isSequence(target) && types.RuntimeNumeric(target.Arguments()[0])
	default:
		return validSequenceResult(op, target)
	}
}

func validSequenceResult(op string, target *types.Type) bool {
	if target.Kind() != types.Result {
		return false
	}
	args := target.Arguments()
	if !types.Equal(args[1], types.Text) || !isSequence(args[0]) {
		return false
	}
	return !methods.DenseNumeric(op) || types.RuntimeNumeric(args[0].Arguments()[0])
}

func containsDynamicTensor(t *types.Type) bool {
	switch t.Kind() {
	case types.Tensor:
		_, known := t.SequenceRank()
		return !known
	case types.Result, types.Option:
		return slices.ContainsFunc(t.Arguments(), containsDynamicTensor)
	default:
		return false
	}
}

func isSequence(t *types.Type) bool {
	switch t.Kind() {
	case types.Array, types.Matrix, types.Tensor:
		return true
	default:
		return false
	}
}
