package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
)

type updateSnapshot struct {
	slot    uint32
	replace []func(object.Object) object.Object
}

func (*updateSnapshot) Type() object.ObjectType { return "VM_UPDATE_PATH" }
func (*updateSnapshot) Inspect() string         { return "<update path>" }

func (m *machine) mixedUpdateOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.UpdateBegin:
		return m.beginUpdate(inst.Arg)
	case bytecode.UpdateField:
		return m.updateField(inst.Arg)
	case bytecode.UpdateIndex:
		return m.updateIndex(inst.Arg == 1)
	case bytecode.UpdateCommit:
		return m.commitUpdate(inst.Arg)
	default:
		return m.nominalOperation(inst)
	}
}

func (m *machine) beginUpdate(slot uint32) *object.Error {
	args, failure := m.take(1)
	if failure != nil {
		return failure
	}
	value := args[0]
	if failure := m.push(&updateSnapshot{slot: slot}); failure != nil {
		return failure
	}
	return m.push(value)
}

func (m *machine) updateField(index uint32) *object.Error {
	args, failure := m.take(2)
	if failure != nil {
		return failure
	}
	plan := m.program.Records[index]
	record, failure := checkedRecord(args[1], plan.Layout)
	if failure != nil {
		return failure
	}
	name := plan.Fields[0]
	old, ok := record.Get(name)
	if !ok {
		return invalid("invalid update field")
	}
	return m.appendUpdate(args[0], old, func(value object.Object) object.Object {
		updated, ok := record.With(name, value)
		if !ok {
			return invalid("invalid record update value")
		}
		return updated
	})
}

func (m *machine) updateIndex(insert bool) *object.Error {
	args, failure := m.take(3)
	if failure != nil {
		return failure
	}
	old, replace, failure := evaluator.CaptureIndexedUpdate(args[1], args[2], insert)
	if failure != nil {
		return failure
	}
	return m.appendUpdate(args[0], old, replace)
}

func (m *machine) appendUpdate(value, old object.Object, replace func(object.Object) object.Object) *object.Error {
	snapshot, ok := value.(*updateSnapshot)
	if !ok {
		return invalid("update snapshot missing")
	}
	if len(snapshot.replace) >= bytecode.MaxStack {
		return invalid("update path limit exceeded")
	}
	snapshot.replace = append(snapshot.replace, replace)
	if old == nil {
		old = &object.Unit{}
	}
	if failure := m.push(snapshot); failure != nil {
		return failure
	}
	return m.push(old)
}

func (m *machine) commitUpdate(slot uint32) *object.Error {
	args, failure := m.take(2)
	if failure != nil {
		return failure
	}
	snapshot, ok := args[0].(*updateSnapshot)
	if !ok || snapshot.slot != slot {
		return invalid("update snapshot mismatch")
	}
	root, failure := snapshot.rebuild(args[1])
	if failure != nil {
		return failure
	}
	leaf := args[1]
	if failure := m.push(root); failure != nil {
		return failure
	}
	if failure := m.store(slot); failure != nil {
		return failure
	}
	m.stack[len(m.stack)-1] = leaf
	return nil
}

func (s *updateSnapshot) rebuild(value object.Object) (object.Object, *object.Error) {
	if len(s.replace) == 0 {
		return nil, invalid("empty update path")
	}
	for i := len(s.replace) - 1; i >= 0; i-- {
		value = s.replace[i](value)
		if failure, ok := value.(*object.Error); ok {
			return nil, failure
		}
		if value == nil {
			return nil, invalid("invalid rebuilt update value")
		}
	}
	return value, nil
}
