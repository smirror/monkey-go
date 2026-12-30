package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func recordLayout(t *testing.T) *types.Type {
	t.Helper()
	layout, err := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

func TestVMRecordInstructionErrors(t *testing.T) {
	plan := bytecode.RecordPlan{Layout: recordLayout(t), Fields: []string{"x"}}
	p := programForTest(t, bytecode.Instruction{Op: bytecode.RecordNew}, bytecode.Instruction{Op: bytecode.Halt})
	p.Records = []bytecode.RecordPlan{plan}
	assertVMFailure(t, p, "stack underflow")
	p = programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.RecordField}, bytecode.Instruction{Op: bytecode.Halt})
	p.Records = []bytecode.RecordPlan{plan}
	assertVMFailure(t, p, "record layout mismatch")
}

func TestVMRecordPatternNominalIdentity(t *testing.T) {
	layout, other := recordLayout(t), recordLayout(t)
	value, ok := object.NewRecord(other, []object.Object{&object.Integer{Value: 42}})
	if !ok {
		t.Fatal("record construction failed")
	}
	plan := bytecode.PatternPlan{{Kind: bytecode.PatternRecord}, {Kind: bytecode.PatternBind}}
	records := []bytecode.RecordPlan{{Layout: layout, Fields: []string{"x"}}}
	if _, failure := collectPatternBindings(plan, value, records); failure == nil {
		t.Fatal("same shape with different nominal identity accepted")
	}
	value, ok = object.NewRecord(layout, []object.Object{&object.Integer{Value: 42}})
	if !ok {
		t.Fatal("record construction failed")
	}
	bindings, failure := collectPatternBindings(plan, value, records)
	if failure != nil {
		t.Fatal(failure)
	}
	if len(bindings) != 1 || bindings[0].value.Inspect() != "42" {
		t.Fatal("wrong bindings", bindings)
	}
}
