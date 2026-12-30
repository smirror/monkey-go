package vm

import (
	"monkey-go/src/bytecode"
	"testing"
)

func TestMalformedTemplateInstructions(t *testing.T) {
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.MakeTemplate}, bytecode.Instruction{Op: bytecode.Halt}), "template index out of bounds")
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.Specialize}, bytecode.Instruction{Op: bytecode.Halt}), "function index out of bounds")
	p := programForTest(t, bytecode.Instruction{Op: bytecode.MakeTemplate}, bytecode.Instruction{Op: bytecode.Halt})
	p.Templates = []bytecode.Template{{Captures: []uint32{2}}}
	assertVMFailure(t, p, "template capture slot out of bounds")
	p = programForTest(t, bytecode.Instruction{Op: bytecode.MakeTemplate}, bytecode.Instruction{Op: bytecode.CallValue}, bytecode.Instruction{Op: bytecode.Halt})
	p.Templates = []bytecode.Template{{}}
	assertVMFailure(t, p, "invalid function closure")
}
