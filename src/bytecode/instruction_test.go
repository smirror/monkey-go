package bytecode

import (
	"bytes"
	"math"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestInstructionRoundTrip(t *testing.T) {
	instructions := []Instruction{{Constant, 0}, {Store, 1}, {Load, 1}, {Binary, 0}, {Negate, 0}, {Not, 0}, {Pop, 0}, {Jump, 12}, {JumpFalse, 12}, {JumpTrue, 12}, {Array, 2}, {Tuple, 2}, {Destructure, 0}, {Index, 0}, {Halt, 0}, {Return, 0}, {CheckHashKey, 0}, {HashMap, 2}}
	for op := Constant; op <= OpDefer; op++ {
		instructions = append(instructions, Instruction{Op: op})
	}
	encoded, err := Encode(instructions)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range instructions {
		got, err := Decode(encoded, i)
		if err != nil || got != want {
			t.Fatalf("decode %d: %v %v, want %v", i, got, err, want)
		}
	}
}

func TestVersionOneEncoding(t *testing.T) {
	got, err := Encode([]Instruction{{Constant, 0x12345678}, {Halt, 0}})
	want := []byte{1, 0x78, 0x56, 0x34, 0x12, 13, 0, 0, 0, 0}
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("v1 encoding: %x %v", got, err)
	}
}

func TestInvalidInstructions(t *testing.T) {
	for _, inst := range []Instruction{{0, 0}, {Binary, 999}, {Halt, 1}, {CheckHashKey, 1}, {InputStream, 1}, {ReadBytes, 1}, {WriteBytes, 1}, {HostCallI64, 1}} {
		if _, err := Encode([]Instruction{inst}); err == nil {
			t.Fatal("accepted invalid instruction")
		}
	}
	for _, pc := range []int{-1, 0, 2} {
		if _, err := Decode([]byte{1, 0}, pc); err == nil {
			t.Fatal("accepted truncated instruction")
		}
	}
	if _, err := Decode(make([]byte, InstructionWidth), 0); err == nil {
		t.Fatal("decoded invalid opcode")
	}
}

func TestBinaryOperatorRoundTrip(t *testing.T) {
	for _, symbol := range binarySymbols {
		arg, ok := BinaryOperand(symbol)
		if !ok {
			t.Fatalf("unknown operator %q", symbol)
		}
		got, found := BinarySymbol(arg)
		if !found {
			t.Fatalf("unknown operator operand %d", arg)
		}
		if got != symbol {
			t.Fatalf("operator roundtrip: %q", symbol)
		}
	}
	if _, ok := BinaryOperand("?"); ok {
		t.Fatal("accepted unknown symbol")
	}
}

func TestLiteralValues(t *testing.T) {
	for _, tc := range []struct {
		literal Literal
		inspect string
	}{
		{Literal{Kind: types.Integer, Integer: 42}, "42"},
		{Literal{Kind: types.Float, Float: 42}, "42.0"},
		{Literal{Kind: types.Boolean, Bool: true}, "true"},
		{Literal{Kind: types.String, Text: "text"}, "text"},
		{Literal{Kind: types.Unit}, "()"},
	} {
		value, err := tc.literal.Value()
		if err != nil || value.Inspect() != tc.inspect {
			t.Fatal(tc, value, err)
		}
	}
	for _, literal := range []Literal{{Kind: types.Invalid}, {Kind: types.Float, Float: math.Inf(1)}, {Kind: types.Float, Float: math.NaN()}} {
		if _, err := literal.Value(); err == nil {
			t.Fatal("accepted invalid constant")
		}
	}
}

func TestProgramValidation(t *testing.T) {
	validCode, _ := Encode([]Instruction{{Constant, 0}, {Halt, 0}})
	valid := Program{Version: Version, Code: validCode, Constants: []Literal{{Kind: types.Unit}}, Spans: make([]token.Span, 2)}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Program){
		func(p *Program) { p.Version++ },
		func(p *Program) { p.Code = []byte{0} },
		func(p *Program) { p.Spans = nil },
		func(p *Program) { p.Slots = MaxSlots + 1 },
		func(p *Program) { p.Constants[0].Kind = types.Invalid },
		func(p *Program) { p.Constants = nil },
	} {
		p := valid
		p.Constants = append([]Literal(nil), valid.Constants...)
		change(&p)
		if err := p.Validate(); err == nil {
			t.Fatalf("accepted invalid program: %+v", p)
		}
	}
	if err := (*Program)(nil).Validate(); err == nil {
		t.Fatal("accepted nil program")
	}
}

func TestOperandValidation(t *testing.T) {
	for _, inst := range []Instruction{{Load, 1}, {Store, 1}, {Jump, 0}, {JumpFalse, 2}, {Array, MaxStack + 1}, {Tuple, 0}, {Tuple, MaxStack + 1}, {HashMap, MaxStack/2 + 1}, {HashMap, ^uint32(0)}} {
		data, _ := Encode([]Instruction{inst, {Halt, 0}})
		p := &Program{Version: Version, Code: data, Spans: make([]token.Span, 2), Slots: 1}
		if err := p.Validate(); err == nil {
			t.Fatal("accepted invalid operand", inst)
		}
	}
	data, _ := Encode([]Instruction{{Pop, 0}})
	p := &Program{Version: Version, Code: data, Spans: make([]token.Span, 1)}
	if err := p.Validate(); err == nil {
		t.Fatal("accepted missing Halt")
	}
}

func TestProgramRejectsUnknownOpcode(t *testing.T) {
	p := &Program{Version: Version, Code: make([]byte, InstructionWidth), Spans: make([]token.Span, 1)}
	if err := p.Validate(); err == nil {
		t.Fatal("accepted unknown opcode")
	}
}

func FuzzInstructionCodec(f *testing.F) {
	f.Add([]byte{byte(Constant), 0, 0, 0, 0}, 0)
	f.Add([]byte{byte(Pop), 0, 0, 0, 0, byte(Load), 0x78, 0x56, 0x34, 0x12}, 1)
	f.Add([]byte{byte(Halt)}, -1)
	f.Fuzz(func(t *testing.T, data []byte, pc int) {
		inst, err := Decode(data, pc)
		if err != nil {
			return
		}
		encoded, err := Encode([]Instruction{inst})
		if err != nil {
			t.Fatal(err)
		}
		start := pc * InstructionWidth
		if !bytes.Equal(data[start:start+InstructionWidth], encoded) {
			t.Fatalf("changed bytes at pc %d: %x", pc, encoded)
		}
	})
}
