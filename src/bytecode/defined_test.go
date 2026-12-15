package bytecode

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestConversionAndMatrixValidation(t *testing.T) {
	code, err := Encode([]Instruction{{Op: Matrix, Arg: MatrixOperand(1, 2)}, {Op: Convert}, {Op: Halt}})
	if err != nil {
		t.Fatal(err)
	}
	array, _ := types.Apply(types.Array, types.I64)
	wrap, _ := types.NewDefined("A", array)
	p := &Program{Code: code, Spans: make([]token.Span, 3), Version: Version, TypeTargets: []*types.Type{wrap, array}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []*types.Type{nil, types.UnitType} {
		p.TypeTargets[0] = bad
		if err := p.Validate(); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	p.TypeTargets[0] = wrap
	for _, arg := range []uint32{0, MatrixOperand(1, 0), MatrixOperand(0, 2), MatrixOperand(MaxStack, 2), 0xffffffff} {
		p.Code, _ = Encode([]Instruction{{Op: Matrix, Arg: arg}, {Op: Convert}, {Op: Halt}})
		if err := p.Validate(); err == nil {
			t.Fatalf("invalid dimensions %x", arg)
		}
	}
}

func TestNumericParserTarget(t *testing.T) {
	p := Program{TypeTargets: []*types.Type{types.I64, types.Text}}
	if err := p.validateTypeTarget(Instruction{Op: NumericParser}); err != nil {
		t.Fatal(err)
	}
	for _, arg := range []uint32{1, 2} {
		if err := p.validateTypeTarget(Instruction{Op: NumericParser, Arg: arg}); err == nil {
			t.Fatal(arg)
		}
	}
}

func TestSignatureModes(t *testing.T) {
	sig, err := types.Callable([]types.Parameter{{Type: types.I64, ByName: true}}, types.Bool)
	if err != nil {
		t.Fatal(err)
	}
	good := Function{Signature: sig, Arity: 1, ByName: []bool{true}}
	if !good.validSignature() {
		t.Fatal("valid lazy signature rejected")
	}
	for _, bad := range []Function{{Signature: sig}, {Signature: sig, Arity: 1}, {Signature: sig, Thunk: true}, {Signature: types.I64}} {
		if bad.validSignature() {
			t.Fatal("invalid signature", bad)
		}
	}
}
