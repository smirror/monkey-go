package bytecode

import (
	"monkey-go/src/token"
	"testing"
)

func TestFunctionRegionValidation(t *testing.T) {
	code := []Instruction{{Jump, 3}, {Load, 0}, {Return, 0}, {Halt, 0}}
	build := func(ins []Instruction, fn Function) *Program {
		b, err := Encode(ins)
		if err != nil {
			t.Fatal(err)
		}
		return &Program{Version: Version, Code: b, Spans: make([]token.Span, len(ins)), Functions: []Function{fn}}
	}
	fn := Function{Entry: 1, End: 3, Slots: 1, Arity: 1}
	if err := build(code, fn).Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Function{{Entry: 0, End: 3}, {Entry: 1, End: 4}, {Entry: 1, End: 3, Arity: 2, Slots: 1}} {
		if err := build(code, bad).Validate(); err == nil {
			t.Fatal("accepted invalid region", bad)
		}
	}
	for _, bad := range []Instruction{{Jump, 1}, {Jump, 2}, {Jump, 0}} {
		badCode := append([]Instruction(nil), code...)
		badCode[0] = bad
		if err := build(badCode, fn).Validate(); err == nil {
			t.Fatal("accepted invalid region skip", bad)
		}
	}
	badCode := append([]Instruction(nil), code...)
	badCode[1] = Instruction{Jump, 3}
	if err := build(badCode, fn).Validate(); err == nil {
		t.Fatal("accepted cross-region jump")
	}
}
func TestPropagationBoundaries(t *testing.T) {
	if _, err := Encode([]Instruction{{Propagate, 1}}); err == nil {
		t.Fatal("operand accepted")
	}
	program := &Program{Functions: []Function{{Entry: 1, End: 3}}}
	inst := Instruction{Op: Propagate}
	if err := program.validateOperand(inst, 0, 4); err == nil {
		t.Fatal("root propagation accepted")
	}
	if err := program.validateOperand(inst, 1, 4); err != nil {
		t.Fatal(err)
	}
	program.Functions[0].Thunk = true
	if err := program.validateOperand(inst, 1, 4); err == nil {
		t.Fatal("thunk propagation accepted")
	}
}
