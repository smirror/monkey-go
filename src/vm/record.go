package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func (m *machine) recordOperation(inst bytecode.Instruction) *object.Error {
	plan := m.program.Records[inst.Arg]
	if inst.Op == bytecode.RecordNew {
		return m.newRecord(plan)
	}
	return m.readRecord(plan)
}

func (m *machine) newRecord(plan bytecode.RecordPlan) *object.Error {
	args, failure := m.take(uint32(len(plan.Fields)))
	if failure != nil {
		return failure
	}
	values := make([]object.Object, len(args))
	for i, name := range plan.Fields {
		index, _, _ := plan.Layout.FieldIndex(name)
		values[index] = args[i]
	}
	record, ok := object.NewRecord(plan.Layout, values)
	if !ok {
		return invalid("invalid checked record layout")
	}
	return m.push(record)
}

func checkedRecord(value object.Object, layout *types.Type) (*object.Record, *object.Error) {
	record, ok := value.(*object.Record)
	if !ok || !record.HasLayout(layout) {
		return nil, invalid("record layout mismatch")
	}
	return record, nil
}

func (m *machine) readRecord(plan bytecode.RecordPlan) *object.Error {
	args, failure := m.take(1)
	if failure != nil {
		return failure
	}
	record, failure := checkedRecord(args[0], plan.Layout)
	if failure != nil {
		return failure
	}
	value, ok := record.Get(plan.Fields[0])
	if !ok {
		return invalid("invalid record field")
	}
	return m.push(value)
}
