package parser

import (
	"monkey-go/src/ast"
	"testing"
)

func TestOwnershipModifier(t *testing.T) {
	const decl = "affine struct Ticket<T> {n: T}"
	p := parseLocatedProgram(t, "let affine = 1; affine\nstruct Box {}\n"+decl)
	if len(p.Statements) != 4 || p.Statements[2].String() != "struct Box {}" {
		t.Fatal(p.String())
	}
	stmt := p.Statements[3]
	checkSpanText(t, stmt.Span(), decl)
	if copy := ast.Modify(stmt, func(n ast.Node) ast.Node { return n }); copy.String() != decl {
		t.Fatal(copy.String())
	}
}
