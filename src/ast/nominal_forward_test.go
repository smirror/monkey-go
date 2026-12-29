package ast_test

import (
	"monkey-go/src/ast"
	"slices"
	"testing"
)

func TestIndependentTypeDelimitsForwardGroups(t *testing.T) {
	nodes := parseModifyProgram(t, `
struct First { next: Later }
let key = 1
let value = lookup(key)
enum Later { Empty }
import data as m
let tail = 2
type UserId i64
struct User { id: UserId }
`).Statements
	end, group := ast.NominalForwardGroup(nodes, 0)
	if end != 5 || !slices.Equal(group, []ast.Statement{nodes[0], nodes[3]}) {
		t.Fatalf("expected First and Later through the literal import, got end=%d group=%v", end, group)
	}
	for _, start := range []int{-1, 1, 6, len(nodes)} {
		if end, group := ast.NominalForwardGroup(nodes, start); end != start || len(group) != 0 {
			t.Fatalf("unexpected group at %d: end=%d group=%v", start, end, group)
		}
	}
	end, group = ast.NominalForwardGroup(nodes, 7)
	if end != 8 || !slices.Equal(group, nodes[7:]) {
		t.Fatalf("separate User group: end=%d group=%v", end, group)
	}
}

func TestForwardImportBoundaries(t *testing.T) {
	for _, tc := range []struct {
		binding  string
		eligible bool
		end      int
	}{
		{`import lib`, true, 3},
		{`import "../lib.mk" as lib`, true, 3},
		{`from lib import value`, false, 3},
		{`let lib=import("lib.mk")`, false, 3},
		{`let lib=load("lib.mk")`, false, 3},
		{`let lib=1`, false, 3},
	} {
		nodes := parseModifyProgram(t, `struct A{x:i64};`+tc.binding+`;struct B{x:i64}`).Statements
		binding := nodes[1].(*ast.LetStatement)
		if ast.ForwardImport(binding) != tc.eligible {
			t.Errorf("unexpected import eligibility: %s", tc.binding)
		}
		if end, _ := ast.NominalForwardGroup(nodes, 0); end != tc.end {
			t.Errorf("%s: end=%d, want %d", tc.binding, end, tc.end)
		}
	}
}

func TestInvalidRewrittenImportDelimitsForwardGroup(t *testing.T) {
	for _, change := range []func(*ast.LetStatement){
		func(n *ast.LetStatement) { n.Value.(*ast.CallExpression).Arguments = nil },
		func(n *ast.LetStatement) { n.Value.(*ast.CallExpression).Arguments[0] = n.Name },
		func(n *ast.LetStatement) { n.Mutable = true },
		func(n *ast.LetStatement) { n.Name.Annotation = &ast.TypeExpression{} },
	} {
		nodes := parseModifyProgram(t, `struct A{x:i64};import lib;struct B{x:i64}`).Statements
		binding := nodes[1].(*ast.LetStatement)
		change(binding)
		if end, _ := ast.NominalForwardGroup(nodes, 0); end != 1 || ast.ForwardImport(binding) {
			t.Errorf("crossed invalid import: end=%d", end)
		}
	}
}

func TestAssociatedBindingDelimitsForwardGroup(t *testing.T) {
	nodes := parseModifyProgram(t, `struct A{x:i64};const n=1;struct B{x:i64}`).Statements
	nodes[1].(*ast.LetStatement).AssociatedType = &ast.TypeExpression{}
	if end, group := ast.NominalForwardGroup(nodes, 0); end != 1 || len(group) != 1 {
		t.Fatalf("crossed associated binding: end=%d group=%v", end, group)
	}
}
