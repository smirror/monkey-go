package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"testing"
)

func TestStableBindingClassification(t *testing.T) {
	for _, tc := range []struct {
		name    string
		binding semantic.Binding
		want    bool
	}{
		{"immutable global", semantic.Binding{Kind: semantic.GlobalBinding}, true},
		{"immutable local", semantic.Binding{Kind: semantic.LocalBinding}, true},
		{"mutable", semantic.Binding{Mutable: true}, false},
		{"by name", semantic.Binding{ByName: true}, false},
		{"recursive", semantic.Binding{Recursive: true}, false},
		{"builtin", semantic.Binding{Kind: semantic.BuiltinBinding}, false},
		{"module", semantic.Binding{Kind: semantic.ModuleBinding}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := stableBinding(tc.binding); got != tc.want {
				t.Fatalf("stable = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRefinementRejectsContradictoryTypes(t *testing.T) {
	original, _ := types.Join(types.I64, types.NoneType)
	for _, narrowed := range []*types.Type{nil, types.NeverType, original} {
		got := addRefinement(flowFacts{}, 1, original, narrowed)
		if len(got) != 0 {
			t.Fatalf("invalid fact accepted: %v", got)
		}
	}
}

func TestRefinementDoesNotChangeInput(t *testing.T) {
	original, _ := types.Join(types.I64, types.NoneType)
	base := flowFacts{2: types.Text}
	got := addRefinement(base, 1, original, types.I64)
	if _, exists := base[1]; exists {
		t.Fatal("original facts were changed")
	}
	if !types.Equal(got[1], types.I64) {
		t.Fatal("missing new refinement")
	}
	if !types.Equal(got[2], types.Text) {
		t.Fatal("existing fact was lost")
	}
	empty := addRefinement(nil, 1, original, types.I64)
	if !types.Equal(empty[1], types.I64) {
		t.Fatal("nil fact map was not initialized")
	}
}

func TestBranchMergeRetainsOnlySharedFacts(t *testing.T) {
	left := flowFacts{1: types.I64, 2: types.Bool}
	right := flowFacts{1: types.NoneType, 3: types.Text}
	got := mergeFlow(left, right)
	if len(got) != 1 {
		t.Fatalf("path-local fact escaped: %v", got)
	}
	want, _ := types.Join(types.I64, types.NoneType)
	if !types.Equal(got[1], want) {
		t.Fatal("shared fact was not joined")
	}
}

func TestUnknownBindingCannotNarrow(t *testing.T) {
	c := checker{result: &Result{Analysis: &semantic.Analysis{}}}
	base := flowFacts{}
	got := c.refineBinding(&ast.Identifier{}, base, func(*types.Type) *types.Type {
		t.Fatal("unknown binding reached refinement")
		return nil
	})
	if len(got) != 0 {
		t.Fatal("unknown binding acquired a fact")
	}
}

func TestResultAlternativePreservesNonResult(t *testing.T) {
	if !types.Equal(resultAlternative(types.I64, true), types.I64) {
		t.Fatal("non-Result changed")
	}
}
