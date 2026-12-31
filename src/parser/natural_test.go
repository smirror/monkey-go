package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestNaturalSyntax(t *testing.T) {
	const source = `struct Mat<T, const N> {m: Matrix<T> shape(N, 2)}`
	decl := parseLocatedProgram(t, source).Statements[0].(*ast.StructStatement)
	assertTypeSyntax(t, decl.TypeParameters[1], "const N", "const N")
	assertTypeSyntax(t, decl.Fields[0].Shape[1], "2", "2")
	copy := ast.Modify(decl, func(node ast.Node) ast.Node { return node }).(*ast.StructStatement)
	if copy.String() != source || copy.Fields[0].Shape[0] == decl.Fields[0].Shape[0] {
		t.Fatal("lost or shared shape syntax:", copy)
	}
	parseLocatedProgram(t, `let f:fn<const N>(Tag<N>)->Tag<N> = id; f<0x41>(Tag<65>{})`)
	for _, source := range []string{
		`let x: Mat<-1,2> = 0`, `let x: Mat<1+1,2> = 0`, `let x: Mat<01,2> = 0`,
		`struct V<const N>{x:Array<i64> shape(-1)}`, `struct V<const N>{x:Array<i64> shape(N+1)}`,
		`struct V<const N>{x:Array<i64> shape N}`, `struct V<const N>{x:Array<i64> shape(N.)}`,
		`fn f<const N,N>(){}`, `fn f<const N:Reader>(){}`,
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatal("accepted", source)
		}
	}
}
