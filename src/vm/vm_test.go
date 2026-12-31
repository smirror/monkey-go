package vm

import (
	"bytes"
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
	if len(result.Diagnostics) != 0 || result.Value.Inspect() != "[1;]" {
		t.Fatal(result)
	}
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

func TestIntegerOperandStackLimits(t *testing.T) {
	constant := bytecode.Instruction{Op: bytecode.Constant}
	add, _ := bytecode.BinaryOperand("+")
	binary := bytecode.Instruction{Op: bytecode.Binary, Arg: add}
	halt := bytecode.Instruction{Op: bytecode.Halt}
	assertVMFailure(t, programForTest(t, constant, binary, halt), "stack underflow")
	code := make([]bytecode.Instruction, bytecode.MaxStack+1)
	for i := range code {
		code[i] = constant
	}
	assertVMFailure(t, programForTest(t, append(code, binary, halt)...), "stack overflow")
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

func TestDirectCallFrame(t *testing.T) {
	p := programForTest(t,
		bytecode.Instruction{Op: bytecode.Constant},
		bytecode.Instruction{Op: bytecode.Call},
		bytecode.Instruction{Op: bytecode.Jump, Arg: 5},
		bytecode.Instruction{Op: bytecode.Load},
		bytecode.Instruction{Op: bytecode.Return},
		bytecode.Instruction{Op: bytecode.Halt})
	p.Functions = []bytecode.Function{{Entry: 3, End: 5, Slots: 1, Arity: 1}}
	got := Run(p)
	if len(got.Diagnostics) != 0 || got.Value.Inspect() != "1" {
		t.Fatal(got)
	}
	p.Functions[0].ByName = []bool{true}
	assertVMFailure(t, p, "direct call requires")
	p.Functions[0] = bytecode.Function{Entry: 3, End: 5, Slots: 2, Arity: 1, Captures: []uint32{0}}
	assertVMFailure(t, p, "direct call requires")
}

func TestRejectInvalidTailBeforeOutput(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Print, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt})
	var out bytes.Buffer
	opts := Options{Stdout: &out}
	s := NewSession(opts)
	bad := *p
	bad.Code = bytes.Clone(p.Code)
	bad.Code[len(bad.Code)-bytecode.InstructionWidth] = 0
	if got := RunWithOptions(&bad, opts); len(got.Diagnostics) != 1 {
		t.Fatal(got, out.String())
	}
	rejected, accepted := s.Append(&bad)
	if accepted || len(rejected.Diagnostics) != 1 {
		t.Fatal(rejected)
	}
	if out.Len() != 0 {
		t.Fatalf("output from rejected image: %q", out.String())
	}
	got, accepted := s.Append(p)
	if !accepted || len(got.Diagnostics) != 0 {
		t.Fatal(got)
	}
	if out.String() != "1\n" {
		t.Fatal(out.String())
	}
}
