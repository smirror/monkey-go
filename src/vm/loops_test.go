package vm

import (
	"monkey-go/src/bytecode"
	"testing"
)

func TestLoopMarkerValidation(t *testing.T){
	halt:=bytecode.Instruction{Op:bytecode.Halt}
	for _,tc:=range []struct{instructions []bytecode.Instruction;want string}{
		{[]bytecode.Instruction{{Op:bytecode.JumpBack},halt},"backward jump"},
		{[]bytecode.Instruction{{Op:bytecode.LoopReset},halt},"inactive loop"},
		{[]bytecode.Instruction{{Op:bytecode.LoopEnter},{Op:bytecode.LoopEnter},halt},"duplicate active"},
		{[]bytecode.Instruction{{Op:bytecode.LoopEnter},halt},"active loop"},
		{[]bytecode.Instruction{{Op:bytecode.ForNext},halt},"no active for"},
		{[]bytecode.Instruction{{Op:bytecode.ForEnter},halt},"stack underflow"},
		{[]bytecode.Instruction{{Op:bytecode.Range},halt},"argument count"},
	}{
		assertVMFailure(t,programForTest(t,tc.instructions...),tc.want)
	}
}
