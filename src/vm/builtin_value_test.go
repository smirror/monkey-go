package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/evaluator"
	"testing"
)

func TestCompiledBuiltinOperands(t *testing.T) {
	for index := uint32(0); ; index++ {
		name, ok := bytecode.BuiltinName(index)
		if !ok {
			break
		}
		operand, ok := bytecode.BuiltinOperand(name)
		if !ok || operand != index {
			t.Fatal("operand mismatch", name)
		}
		if _, ok := evaluator.LookupValueBuiltin(name); !ok {
			t.Fatal("missing runtime builtin", name)
		}
	}
	for _, name := range []string{"print", "input", "import", "read_file", "write_file", "input_stream", "readFile", "writeFile", "inputStream", "args"} {
		if _, ok := bytecode.BuiltinOperand(name); ok {
			t.Fatal("capability in bytecode allowlist", name)
		}
		if _, ok := evaluator.LookupValueBuiltin(name); ok {
			t.Fatal("capability exposed to VM", name)
		}
	}
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.BuiltinValue, Arg: 9999}, bytecode.Instruction{Op: bytecode.Halt}), "unknown compiled builtin")
}

func TestInvalidCallSiteMetadata(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Halt})
	p.CallNames = map[int]string{0: "not_a_call"}
	assertVMFailure(t, p, "invalid call site instruction")
	p.CallNames = map[int]string{1: "outside"}
	assertVMFailure(t, p, "invalid call site metadata")
}
