package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestLabelIdentitySurvivesASTCopy(t *testing.T) {
	program := parseModifyProgram(t, "outer: for i in [1] { break outer; }")
	copyTree := ast.Modify(program, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	original := program.Statements[0].(*ast.ForInStatement)
	copied := copyTree.Statements[0].(*ast.ForInStatement)
	control := copied.Body.Statements[0].(*ast.BreakStatement)
	if !control.Label.Matches(copied.Label) || !copied.Label.Matches(original.Label) {
		t.Fatal("copy changed target identity")
	}
	origin := ast.NewSyntaxContext()
	other := ast.NewSyntaxContext()
	if control.Label.InContext(origin).Matches(copied.Label.InContext(other)) {
		t.Fatal("independent macro expansions alias targets")
	}
	if !control.Label.InContext(origin).Matches(copied.Label.InContext(origin)) {
		t.Fatal("declaration and reference lost common expansion identity")
	}
	copied.Label = ast.LoopLabel{}
	if !original.Label.Present() {
		t.Fatal("copy modified original label")
	}
}
