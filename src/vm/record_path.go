package vm

import "monkey-go/src/object"

type recordPathSnapshot struct {
	index   uint32
	parents []*object.Record
}

func (*recordPathSnapshot) Type() object.ObjectType { return "VM_RECORD_PATH" }
func (*recordPathSnapshot) Inspect() string         { return "<record path>" }

func (m *machine) captureRecordPath(index uint32) *object.Error {
	args, failure := m.take(1)
	if failure != nil {
		return failure
	}
	snapshot, leaf, failure := m.recordPathSnapshot(index, args[0])
	if failure != nil {
		return failure
	}
	if failure = m.push(snapshot); failure != nil {
		return failure
	}
	return m.push(leaf)
}

func (m *machine) recordPathSnapshot(index uint32, value object.Object) (*recordPathSnapshot, object.Object, *object.Error) {
	snapshot := &recordPathSnapshot{index: index}
	for _, step := range m.program.RecordPaths[index].Steps {
		plan := m.program.Records[step]
		parent, failure := checkedRecord(value, plan.Layout)
		if failure != nil {
			return nil, nil, failure
		}
		snapshot.parents = append(snapshot.parents, parent)
		var ok bool
		value, ok = parent.Get(plan.Fields[0])
		if !ok {
			return nil, nil, invalid("invalid record path field")
		}
	}
	return snapshot, value, nil
}

func (m *machine) commitRecordPath(index uint32) *object.Error {
	args, failure := m.take(2)
	if failure != nil {
		return failure
	}
	snapshot, ok := args[0].(*recordPathSnapshot)
	if !ok || snapshot.index != index {
		return invalid("record path snapshot mismatch")
	}
	leaf := args[1]
	root, failure := m.rebuildRecordPath(snapshot, leaf)
	if failure != nil {
		return failure
	}
	if failure = m.push(root); failure != nil {
		return failure
	}
	if failure = m.store(m.program.RecordPaths[index].Slot); failure != nil {
		return failure
	}
	m.stack[len(m.stack)-1] = leaf
	return nil
}

func (m *machine) rebuildRecordPath(snapshot *recordPathSnapshot, value object.Object) (object.Object, *object.Error) {
	steps := m.program.RecordPaths[snapshot.index].Steps
	for i := len(steps) - 1; i >= 0; i-- {
		plan := m.program.Records[steps[i]]
		updated, ok := snapshot.parents[i].With(plan.Fields[0], value)
		if !ok {
			return nil, invalid("invalid record update value")
		}
		value = updated
	}
	return value, nil
}
