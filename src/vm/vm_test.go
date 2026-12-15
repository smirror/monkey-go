package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func programForTest(t *testing.T, instructions ...bytecode.Instruction) *bytecode.Program {
	t.Helper()
	code, err := bytecode.Encode(instructions)
	if err != nil {
		t.Fatal(err)
	}
	return &bytecode.Program{
		Version: bytecode.Version, Code: code, Slots: 1, Spans: make([]token.Span, len(instructions)),
		Constants: []bytecode.Literal{{Kind: types.Integer, Integer: 1}},
	}
}

func assertVMFailure(t *testing.T, program *bytecode.Program, want string) {
	t.Helper()
	result := Run(program)
	if len(result.Diagnostics) != 1 {
		t.Fatal("expected VM diagnostic", result)
	}
	if !strings.Contains(result.Diagnostics[0].Message, want) {
		t.Fatalf("diagnostic %q, want %q", result.Diagnostics[0].Message, want)
	}
}

func TestMatrixInstruction(t *testing.T) {
	code := bytecode.Instruction{Op: bytecode.Matrix, Arg: bytecode.MatrixOperand(1, 1)}
	halt := bytecode.Instruction{Op: bytecode.Halt}
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, code, halt)
	result := Run(p)
	if len(result.Diagnostics) != 0 || result.Value.Inspect() != "[1;]" { t.Fatal(result) }
	assertVMFailure(t, programForTest(t, code, halt), "stack underflow")
}

func TestVMRejectsMalformedStackPrograms(t *testing.T) {
	for _, op := range []bytecode.Opcode{bytecode.Pop, bytecode.Store, bytecode.Binary, bytecode.Index, bytecode.Negate, bytecode.Not, bytecode.Complement} {
		assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: op}, bytecode.Instruction{Op: bytecode.Halt}), "stack underflow")
	}
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.Array, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt}), "stack underflow")
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.Tuple, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt}), "stack underflow")
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.Load}, bytecode.Instruction{Op: bytecode.Halt}), "uninitialized")
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.JumpFalse, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt}), "stack underflow")
}

func TestVMChecksControlTypes(t *testing.T) {
	for _, inst := range []bytecode.Instruction{{Op: bytecode.Not}, {Op: bytecode.JumpFalse, Arg: 2}} {
		assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, inst, bytecode.Instruction{Op: bytecode.Halt}), "Bool")
	}
}

func TestVMStackLimitAndValidation(t *testing.T) {
	instructions := make([]bytecode.Instruction, bytecode.MaxStack+2)
	for i := range instructions {
		instructions[i].Op = bytecode.Constant
	}
	instructions[len(instructions)-1].Op = bytecode.Halt
	assertVMFailure(t, programForTest(t, instructions...), "overflow")
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Halt}), "unbalanced")
	assertVMFailure(t, nil, "version")
}
