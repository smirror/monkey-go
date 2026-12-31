package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"testing"
)

func TestLoopMarkerValidation(t *testing.T) {
	halt := bytecode.Instruction{Op: bytecode.Halt}
	for _, tc := range []struct {
		instructions []bytecode.Instruction
		want         string
	}{
		{[]bytecode.Instruction{{Op: bytecode.JumpBack}, halt}, "backward jump"},
		{[]bytecode.Instruction{{Op: bytecode.LoopReset}, halt}, "inactive loop"},
		{[]bytecode.Instruction{{Op: bytecode.LoopEnter}, {Op: bytecode.LoopEnter}, halt}, "duplicate active"},
		{[]bytecode.Instruction{{Op: bytecode.LoopEnter}, halt}, "active loop"},
		{[]bytecode.Instruction{{Op: bytecode.ForNext}, halt}, "no active for"},
		{[]bytecode.Instruction{{Op: bytecode.ForEnter}, halt}, "stack underflow"},
		{[]bytecode.Instruction{{Op: bytecode.Range}, halt}, "argument count"},
	} {
		assertVMFailure(t, programForTest(t, tc.instructions...), tc.want)
	}
}

func TestForNextFlagAndStackLimit(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Return})
	m := machine{program: p, globals: make([]object.Object, 1)}
	if err := m.enterLoop(0, (&object.Range{Stop: 1, Step: 1}).Iterator()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []bool{true, false} {
		if err := m.nextFor(0); err != nil {
			t.Fatal(err)
		}
		if got := m.stack[len(m.stack)-1].(*object.Boolean).Value; got != want {
			t.Fatalf("ForNext returned %t, want %t", got, want)
		}
	}
	m.program = programForTest(t, bytecode.Instruction{Op: bytecode.JumpFalse, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt})
	m.stack = make([]object.Object, bytecode.MaxStack)
	if err := m.nextFor(0); err == nil || err.Message != "stack overflow" || m.pc != 0 {
		t.Fatalf("expected overflow before JumpFalse, got %v at %d", err, m.pc)
	}
}
