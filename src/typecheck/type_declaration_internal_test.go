package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestTypeAliasRejectsFreeVariable(t *testing.T) {
	c := checker{
		result: &Result{}, nodes: make(map[ast.Node]*types.Type),
		typeNames: map[string]*types.Type{"T": types.FreshVariable()},
		declaredTypes: make(map[string]*types.Type),
	}
	node := &ast.TypeAliasStatement{
		Name: token.Token{Literal:"A"},
		Target: &ast.TypeExpression{Form:ast.NamedType, Token:token.Token{Literal:"T"}},
	}
	if c.typeAlias(node) != nil {
		t.Fatal("open alias was accepted")
	}
	if len(c.result.Diagnostics) != 1 {
		t.Fatal("missing open alias diagnostic")
	}
	if c.declaredTypes["A"] != nil {
		t.Fatal("invalid alias was installed")
	}
}
