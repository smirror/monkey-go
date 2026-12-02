package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestMacroIdentifierParameterRenderingRoundTrip(t *testing.T) {
	source := "macro(name: ident, value) { let name = value; name; }"
	literal := parseMacroDefinition(t, "macros.mk", source)
	want := "macro(name: ident, value) {let name = value;name}"
	assertNodeString(t, literal, want)
	if literal.Parameters[0].String() != "name" {
		t.Fatal("identifier rendering includes its declaration annotation")
	}
	roundTrip := parseMacroDefinition(t, "rendered.mk", literal.String())
	assertNodeString(t, roundTrip, want)
	if !roundTrip.Parameters[0].IdentifierParameter || roundTrip.Parameters[1].IdentifierParameter {
		t.Fatal("rendering and parsing changed macro parameter annotations")
	}
}

func TestMacroIdentifierParameterMetadataSurvivesRewriting(t *testing.T) {
	literal := parseMacroDefinition(t, "macros.mk", "macro(name: ident, value) { let name = value; name; }")
	rewriters := map[string]func(ast.Node) ast.Node{
		"Modify": func(n ast.Node) ast.Node {
			return ast.Modify(n, func(n ast.Node) ast.Node { return n })
		},
		"Rewrite": func(n ast.Node) ast.Node {
			return ast.Rewrite(n, func(n ast.Node) (ast.Node, bool) { return n, true })
		},
	}
	for name, rewrite := range rewriters {
		t.Run(name, func(t *testing.T) {
			copied := rewrite(literal).(*ast.MacroLiteral)
			assertNodeString(t, copied, literal.String())
			for i, parameter := range copied.Parameters {
				assertCopiedMacroParameter(t, parameter, literal.Parameters[i])
			}
			copied.Parameters[0].IdentifierParameter = false
			copied.Parameters[0].Value = "changed"
			if !literal.Parameters[0].IdentifierParameter || literal.Parameters[0].Value != "name" {
				t.Fatal("rewriting shared mutable macro parameter metadata")
			}
		})
	}
}

func assertCopiedMacroParameter(t *testing.T, copied, original *ast.Identifier) {
	t.Helper()
	if copied == original {
		t.Fatal("rewriting reused a mutable parameter")
	}
	if *copied != *original {
		t.Fatalf("rewriting changed parameter metadata: got %+v, want %+v", copied, original)
	}
}
