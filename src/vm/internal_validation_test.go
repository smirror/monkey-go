package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestInvalidConstantFailsStep(t *testing.T) {
	m := machine{program: &bytecode.Program{Constants: []bytecode.Literal{{Kind: types.Invalid}}}}
	if m.step(bytecode.Instruction{Op: bytecode.Constant}, token.Span{}) == nil {
		t.Fatal("invalid constant accepted")
	}
}

func TestUnsupportedInternalInstruction(t *testing.T) {
	m := machine{}
	if m.operation(bytecode.Instruction{}, token.Span{}) == nil {
		t.Fatal("invalid internal instruction accepted")
	}
}

func TestArithmeticErrorsTerminateExecution(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Constant, Arg: 1}, bytecode.Instruction{Op: bytecode.Binary, Arg: 3}, bytecode.Instruction{Op: bytecode.Halt})
	p.Constants = append(p.Constants, bytecode.Literal{Kind: types.Integer})
	assertVMFailure(t, p, "division by zero")
}
