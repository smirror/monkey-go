package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestRecordPathSnapshotMismatch(t *testing.T) {
	layout := recordLayout(t)
	p := &bytecode.Program{
		Records:     []bytecode.RecordPlan{{Layout: layout, Fields: []string{"x"}}},
		RecordPaths: []bytecode.RecordPath{{Slot: 0, Steps: []uint32{0}}},
	}
	m := machine{program: p, globals: []object.Object{&object.Integer{Value: 1}}}
	m.stack = []object.Object{&object.Integer{Value: 1}, &object.Integer{Value: 2}}
	if m.commitRecordPath(0) == nil {
		t.Fatal("non-snapshot committed")
	}
	if m.globals[0].Inspect() != "1" {
		t.Fatal("changed root on error")
	}
	m.stack = []object.Object{&object.Integer{Value: 1}}
	if m.captureRecordPath(0) == nil {
		t.Fatal("non-record captured")
	}
	if m.captureRecordPath(0) == nil {
		t.Fatal("underflow accepted")
	}
}

func TestRecordPathCaptureAndCommit(t *testing.T) {
	inner := recordLayout(t)
	outer, err := types.NewStruct("Q", []types.Field{{Name: "p", Type: inner}})
	if err != nil {
		t.Fatal(err)
	}
	p, _ := object.NewRecord(inner, []object.Object{&object.Integer{Value: 20}})
	q, _ := object.NewRecord(outer, []object.Object{p})
	records := []bytecode.RecordPlan{{Layout: outer, Fields: []string{"p"}}, {Layout: inner, Fields: []string{"x"}}}
	program := &bytecode.Program{Records: records, RecordPaths: []bytecode.RecordPath{{Slot: 0, Steps: []uint32{0, 1}}}}
	cell := &bindingCell{value: q}
	m := machine{program: program, globals: []object.Object{cell}, stack: []object.Object{q}}
	if failure := m.step(bytecode.Instruction{Op: bytecode.RecordCapture}, token.Span{}); failure != nil {
		t.Fatal(failure)
	}
	assertRecordPathCommit(t, &m, cell, q)
}

func assertRecordPathCommit(t *testing.T, m *machine, cell *bindingCell, q *object.Record) {
	t.Helper()
	if len(m.stack) != 2 || m.stack[1].Inspect() != "20" {
		t.Fatal("wrong old value")
	}
	m.stack[1] = &object.Integer{Value: 42}
	if failure := m.step(bytecode.Instruction{Op: bytecode.RecordCommit}, token.Span{}); failure != nil {
		t.Fatal(failure)
	}
	if len(m.stack) != 1 || m.stack[0].Inspect() != "42" {
		t.Fatal("wrong result")
	}
	if cell.value.Inspect() != "Q {p: P {x: 42}}" || q.Inspect() != "Q {p: P {x: 20}}" {
		t.Fatal(cell.value, q)
	}
}

func TestRecordPathInvalidCommitValue(t *testing.T) {
	layout := recordLayout(t)
	p, _ := object.NewRecord(layout, []object.Object{&object.Integer{Value: 1}})
	program := &bytecode.Program{Records: []bytecode.RecordPlan{{Layout: layout, Fields: []string{"x"}}}, RecordPaths: []bytecode.RecordPath{{Steps: []uint32{0}}}}
	m := machine{program: program, globals: []object.Object{p}, stack: []object.Object{p}}
	if failure := m.captureRecordPath(0); failure != nil {
		t.Fatal(failure)
	}
	m.stack[1] = nil
	if failure := m.commitRecordPath(0); failure == nil {
		t.Fatal("nil update accepted")
	}
	if m.globals[0] != p {
		t.Fatal("failed update changed root")
	}
	if m.commitRecordPath(0) == nil {
		t.Fatal("underflow accepted")
	}
}
