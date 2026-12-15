package vm

import (
	"monkey-go/src/evaluator"
	"monkey-go/src/methods"
	"monkey-go/src/object"
)

func (m *machine) sequenceCall(operand uint32) *object.Error {
	op, target, err := m.program.SequenceOperation(operand)
	if err != nil {
		return invalid(err.Error())
	}
	count := uint32(1)
	if methods.TypedSequence(op) {
		count = 2
	}
	args, failure := m.take(count)
	if failure != nil {
		return failure
	}
	return m.push(evaluator.ApplySequence(op, target, args))
}
