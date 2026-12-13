package parser

import (
	"monkey-go/src/ast"
	"testing"
)

func TestBareRecordLiteralSyntax(t *testing.T) {
	p := parseLocatedProgram(t, "let p=lib.Box[Array[i64]]{value:[42]}; p.value")
	v := p.Statements[0].(*ast.LetStatement).Value.(*ast.RecordLiteral)
	if v.Type.String() != "lib.Box[Array[i64]]" || !v.Bare || len(v.Fields) != 1 {
		t.Fatal(v)
	}
	checkSpanText(t, v.Span(), "lib.Box[Array[i64]]{value:[42]}")
}

func TestRecordBracesDoNotConsumeControlBodies(t *testing.T) {
	for _, source := range []string{
		"if flag {} else {}",
		"while flag { break; }",
		"for x in xs { outer: for y in ys { break outer; } }",
		"match p { P{x} => x }",
		"if predicate(P{}) { 1 } else { 0 }",
		"match (P{x:42}) { P{x} => x }",
	} {
		t.Run(source, func(t *testing.T) { parseLocatedProgram(t, source) })
	}
}
