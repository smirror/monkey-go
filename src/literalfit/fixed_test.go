package literalfit

import (
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestDirectFloat32LiteralRounding(t *testing.T) {
	n := &ast.FloatLiteral{Token: token.Token{Literal: "1.0000000596046448"}, Value: 1.0000000596046448}
	v, err := Fixed(n, types.F32)
	if err != nil || v.Float != math.Nextafter32(1, 2) {
		t.Fatal("double rounding", v, err)
	}
	n.Token.Literal = "1e-50"
	v, err = Fixed(n, types.F32)
	if err != nil || v.Float != 0 {
		t.Fatal("underflow", v, err)
	}
	n.Token.Literal = "3.5e38"
	if _, err := Fixed(n, types.F32); err == nil {
		t.Fatal("float overflow accepted")
	}
}
