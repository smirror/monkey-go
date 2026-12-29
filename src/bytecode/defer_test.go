package bytecode

import (
	"monkey-go/src/token"
	"testing"
)

func TestDeferValidation(t *testing.T) {
	validate := func(body ...Instruction) error {
		t.Helper()
		end := uint32(len(body) + 2)
		code := append([]Instruction{{Jump, end}}, body...)
		code = append(code, Instruction{Op: Return}, Instruction{Op: Halt})
		data, err := Encode(code)
		if err != nil {
			t.Fatal(err)
		}
		p := Program{Version: Version, Code: data, Spans: make([]token.Span, len(code)), Functions: []Function{{Entry: 1, End: end}}}
		return p.Validate()
	}
	enter, leave := Instruction{Op: OpDeferEnter}, Instruction{Op: OpDeferLeave}
	prefix, call := Instruction{Op: OpDefer}, Instruction{Op: Print}
	if err := validate(enter, prefix, call, leave); err != nil {
		t.Fatal(err)
	}
	for _, body := range [][]Instruction{
		{prefix, call}, {leave}, {enter, prefix}, {enter, prefix, leave},
		{enter, prefix, {CallValue, MaxStack}},
		{enter, {Jump, 4}, prefix, call, leave},
		{enter, {JumpFalse, 4}, leave, {Op: Pop}},
		{enter, {JumpBack, 1}},
	} {
		if err := validate(body...); err == nil {
			t.Errorf("accepted invalid defer instructions %v", body)
		}
	}
}

func TestDeferOpcodeRestrictions(t *testing.T) {
	call := Instruction{Op: Print}
	for _, op := range []Opcode{OpDeferEnter, OpDeferLeave, OpDefer} {
		if _, err := Encode([]Instruction{{op, 1}}); err == nil {
			t.Errorf("accepted operand for %v", op)
		}
		code, err := Encode([]Instruction{{op, 0}, call, {Op: Halt}})
		if err != nil {
			t.Fatal(err)
		}
		p := Program{Version: Version, Code: code, Spans: make([]token.Span, 3)}
		if err := p.Validate(); err == nil {
			t.Errorf("accepted root defer opcode %v", op)
		}
	}
}
