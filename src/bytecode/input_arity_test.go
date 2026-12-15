package bytecode

import "testing"

func TestValidateInputArity(t *testing.T) {
	var p Program
	for _, n := range []uint32{0, 1, 2, ^uint32(0)} {
		err := p.validateOperand(Instruction{Op: Input, Arg: n}, 0, 1)
		if (err == nil) != (n <= 1) {
			t.Fatal(n, err)
		}
	}
}
