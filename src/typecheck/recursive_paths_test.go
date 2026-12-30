package typecheck

import (
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Exercise the recovery paths separately from the public source tests. An
// indexed receiver already known to be None skips even a divergent bound.
func TestDetachedSlicePaths(t *testing.T) {
	base, bound := &ast.IntegerLiteral{}, &ast.IntegerLiteral{}
	index := &ast.IndexExpression{Left: base, Index: &ast.IntegerLiteral{}}
	row := &ast.SliceExpression{Left: index, Stop: bound}
	p := returnPaths{checker: &checker{nodes: map[ast.Node]*types.Type{index: types.NoneType, bound: types.NeverType}}, collect: true}
	if !p.slicePaths(row) {
		t.Fatal("a missing row must not evaluate the stop expression")
	}
	p.nodes[index] = types.I64
	if p.slicePaths(row) {
		t.Fatal("a present receiver must evaluate the stop expression")
	}
	p.nodes[base] = types.NeverType
	if p.slicePaths(row) {
		t.Fatal("a non-returning receiver cannot produce a slice")
	}
}

func TestRecursiveRecoveryPaths(t *testing.T) {
	p := returnPaths{checker: &checker{nodes: make(map[ast.Node]*types.Type), result: &Result{}}}
	block := &ast.BlockStatement{Statements: []ast.Statement{&ast.BreakStatement{}}}
	if p.statementPath(block) != nil {
		t.Fatal("block with break fell through")
	}
	decl := &ast.TypeStatement{}
	if p.statementPath(decl) != types.UnitType {
		t.Fatal("declaration must preserve Unit fallthrough")
	}
	arg := &ast.IntegerLiteral{}
	p.nodes[arg] = types.NeverType
	call := &ast.CallExpression{Function: &ast.IntegerLiteral{}, Arguments: []ast.Expression{arg}}
	p.result.CallModes = map[*ast.CallExpression][]semantic.ArgumentMode{call: {semantic.UnresolvedMode}}
	if !p.callPaths(call) {
		t.Fatal("a mode not yet resolved must not force an eager exit")
	}
}
