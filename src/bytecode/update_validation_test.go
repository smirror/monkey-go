package bytecode

import "testing"

func TestUpdateOperandBounds(t *testing.T) {
	p := Program{Slots: 1}
	for _, inst := range []Instruction{{Op: UpdateBegin, Arg: 1}, {Op: UpdateCommit, Arg: 1}, {Op: UpdateIndex, Arg: 2}, {Op: UpdateField}} {
		if err := p.validateExtendedUpdate(inst, 0); err == nil {
			t.Fatal(inst)
		}
	}
	for _, inst := range []Instruction{{Op: UpdateBegin}, {Op: UpdateCommit}, {Op: UpdateIndex}, {Op: UpdateIndex, Arg: 1}} {
		if err := p.validateExtendedUpdate(inst, 0); err != nil {
			t.Fatal(inst, err)
		}
	}
}
