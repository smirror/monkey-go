package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"testing"
)

func TestDestructureChecksBeforeBinding(t *testing.T) {
	plan := bytecode.PatternPlan{
		{Kind: bytecode.PatternTuple, Arg: 2},
		{Kind: bytecode.PatternBind, Arg: 0},
		{Kind: bytecode.PatternUnit},
	}
	old := &bindingCell{value: &object.Integer{Value: 1}}
	m := machine{program: &bytecode.Program{Patterns: []bytecode.PatternPlan{plan}}, globals: []object.Object{old}}
	m.stack = []object.Object{&object.Tuple{Elements: []object.Object{&object.Integer{Value: 42}, &object.Boolean{Value: true}}}}
	if failure := m.destructure(0); failure == nil {
		t.Fatal("wrong Unit accepted")
	}
	if m.globals[0] != old {
		t.Fatal("failed match installed a binding")
	}
	assertFreshPatternBinding(t, &m, old)
}

func assertFreshPatternBinding(t *testing.T, m *machine, old *bindingCell) {
	t.Helper()
	value := &object.Integer{Value: 42}
	subject := &object.Tuple{Elements: []object.Object{value, &object.Unit{}}}
	m.stack = []object.Object{subject}
	if failure := m.destructure(0); failure != nil {
		t.Fatal(failure)
	}
	if m.globals[0] != value {
		t.Fatal("new binding missing")
	}
	if old.value.(*object.Integer).Value != 1 {
		t.Fatal("previous capture mutated")
	}
	if len(m.stack) != 1 || m.stack[0] != subject {
		t.Fatal("subject not preserved")
	}
}

func TestDestructureRejectsMalformedRuntimeValues(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Destructure}, bytecode.Instruction{Op: bytecode.Halt})
	p.Patterns = []bytecode.PatternPlan{{{Kind: bytecode.PatternBind}}}
	assertVMFailure(t, p, "stack underflow")

	p = programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Destructure}, bytecode.Instruction{Op: bytecode.Halt})
	p.Patterns = []bytecode.PatternPlan{{{Kind: bytecode.PatternTuple, Arg: 1}, {Kind: bytecode.PatternIgnore}}}
	assertVMFailure(t, p, "shape mismatch")
}
