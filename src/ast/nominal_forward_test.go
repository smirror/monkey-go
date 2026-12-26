package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestIndependentTypeDelimitsForwardGroups(t *testing.T) {
	nodes := parseModifyProgram(t, `
struct First { next: Later }
let key = 1
let value = lookup(key)
enum Later { Empty }
let m = import("data.mk")
let tail = 2
type UserId i64
struct User { id: UserId }
`).Statements
	end, group := ast.NominalForwardGroup(nodes, 0)
	if end != 5 || len(group) != 2 || group[0] != nodes[0] || group[1] != nodes[3] {
		t.Fatalf("expected First and Later through the literal import, got end=%d group=%v", end, group)
	}
	for _, start := range []int{-1, 1, 6, len(nodes)} {
		if end, group := ast.NominalForwardGroup(nodes, start); end != start || len(group) != 0 {
			t.Fatalf("unexpected group at %d: end=%d group=%v", start, end, group)
		}
	}
	end, group = ast.NominalForwardGroup(nodes, 7)
	if end != 8 || len(group) != 1 || group[0] != nodes[7] {
		t.Fatalf("separate User group: end=%d group=%v", end, group)
	}
}

func TestForwardImportBoundaries(t *testing.T) {
	for _, tc := range []struct {
		binding  string
		eligible bool
		end      int
	}{
		{`let lib=import("lib.mk")`, true, 3},
		{`let lib=import(path)`, false, 1},
		{`let lib=import()`, false, 1},
		{`let mut lib=import("lib.mk")`, false, 1},
		{`let lib:Unit=import("lib.mk")`, false, 1},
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

func TestAssociatedBindingDelimitsForwardGroup(t *testing.T) {
	nodes := parseModifyProgram(t, `struct A{x:i64};const n=1;struct B{x:i64}`).Statements
	nodes[1].(*ast.LetStatement).AssociatedType = &ast.TypeExpression{}
	if end, group := ast.NominalForwardGroup(nodes, 0); end != 1 || len(group) != 1 {
		t.Fatalf("crossed associated binding: end=%d group=%v", end, group)
	}
}
