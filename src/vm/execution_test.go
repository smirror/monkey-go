package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
	"testing"
)

func TestExecutionValues(t *testing.T) {
	c := func(arg uint32) bytecode.Instruction { return bytecode.Instruction{Op: bytecode.Constant, Arg: arg} }
	op := func(code bytecode.Opcode) bytecode.Instruction { return bytecode.Instruction{Op: code} }
	arg := func(code bytecode.Opcode, n uint32) bytecode.Instruction {
		return bytecode.Instruction{Op: code, Arg: n}
	}
	for _, tc := range []struct {
		name         string
		instructions []bytecode.Instruction
		want         string
	}{
		{"constant", []bytecode.Instruction{c(0)}, "1"},
		{"global", []bytecode.Instruction{c(0), arg(bytecode.Store, 0), op(bytecode.Pop), arg(bytecode.Load, 0)}, "1"},
		{"binary", []bytecode.Instruction{c(0), c(1), arg(bytecode.Binary, 0)}, "43"},
		{"negate", []bytecode.Instruction{c(1), op(bytecode.Negate)}, "-42"},
		{"not", []bytecode.Instruction{c(2), op(bytecode.Not)}, "false"},
		{"array", []bytecode.Instruction{c(0), c(1), arg(bytecode.Array, 2)}, "[1, 42]"},
		{"index", []bytecode.Instruction{c(0), c(1), arg(bytecode.Array, 2), c(0), op(bytecode.Index)}, "42"},
		{"branch true", []bytecode.Instruction{c(2), arg(bytecode.JumpTrue, 4), c(0), arg(bytecode.Jump, 5), c(1)}, "42"},
		{"branch false", []bytecode.Instruction{c(3), arg(bytecode.JumpFalse, 4), c(0), arg(bytecode.Jump, 5), c(1)}, "42"},
		{"branch not taken", []bytecode.Instruction{c(3), arg(bytecode.JumpTrue, 4), c(0), arg(bytecode.Jump, 5), c(1)}, "1"},
		{"return pending", []bytecode.Instruction{c(0), c(1), op(bytecode.Return)}, "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := programForTest(t, append(tc.instructions, op(bytecode.Halt))...)
			program.Constants = append(program.Constants, bytecode.Literal{Kind: types.Integer, Integer: 42}, bytecode.Literal{Kind: types.Boolean, Bool: true}, bytecode.Literal{Kind: types.Boolean, Bool: false})
			got := Run(program)
			if len(got.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics)
			}
			if got.Value == nil {
				t.Fatal("no result")
			}
			if got.Value.Inspect() != tc.want {
				t.Fatalf("got %s, want %s", got.Value.Inspect(), tc.want)
			}
		})
	}
}

func TestEmptyProgram(t *testing.T) {
	got := Run(programForTest(t, bytecode.Instruction{Op: bytecode.Halt}))
	if len(got.Diagnostics) != 0 {
		t.Fatal(got.Diagnostics)
	}
	if got.Value != nil {
		t.Fatal("unexpected empty-program value")
	}
}

func TestReturnNeedsValue(t *testing.T) {
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.Return}, bytecode.Instruction{Op: bytecode.Halt}), "stack underflow")
}

func TestExecutionRejectsInvalidInternalState(t *testing.T) {
	program := programForTest(t, bytecode.Instruction{Op: bytecode.Halt})
	m := machine{program: program, pc: 1}
	if len(m.run().Diagnostics) == 0 {
		t.Fatal("invalid instruction pointer accepted")
	}
}
