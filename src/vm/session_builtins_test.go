package vm

import (
	"bytes"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
	"testing"
)

func TestVMExplicitOutputGrant(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.Print, Arg: 1}, bytecode.Instruction{Op: bytecode.Halt})
	p.Constants = []bytecode.Literal{{Kind: types.Integer, Integer: 42}}
	assertVMFailure(t, p, "VM output is not granted")
	var out bytes.Buffer
	r := RunWithOptions(p, Options{Stdout: &out})
	if len(r.Diagnostics) != 0 || out.String() != "42\n" || r.Value.Inspect() != "()" {
		t.Fatalf("%+v %q", r, out.String())
	}
}

func TestVMArgumentIsolation(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Arguments}, bytecode.Instruction{Op: bytecode.Halt})
	for _, args := range [][]string{{"one"}, {"two"}} {
		r := RunWithOptions(p, Options{Args: args})
		if len(r.Diagnostics) != 0 || r.Value.Inspect() != "["+args[0]+"]" {
			t.Fatalf("%+v", r)
		}
	}
}

func TestVMInvalidPrintOperand(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.Print, Arg: bytecode.MaxStack + 1}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "print arity exceeds stack limit")
}
