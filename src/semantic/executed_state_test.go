package semantic_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestReconcileActualBranchIdentity(t *testing.T) {
	result := accepted(t, "let flag = true; let x = 1; if (flag) { let x = \"s\"; } else { let x = false; };", nil)
	original := declarationAt(t, result, 1)
	visible := map[ast.Symbol]uint64{original.Symbol: uint64(original.ID)}
	state, err := result.Next.WithExecutedBindings(visible)
	if err != nil {
		t.Fatal(err)
	}
	binding, ok := state.Lookup("x")
	if !ok || binding.ID != original.ID {
		t.Fatal("actual binding was not restored")
	}
	if _, ok := state.Lookup("flag"); ok {
		t.Fatal("unreported name is visible")
	}
	if _, ok := result.Next.Lookup("flag"); !ok {
		t.Fatal("tentative lexical snapshot changed")
	}
}

func TestReconcileRejectsMismatchedRuntimeCells(t *testing.T) {
	result := accepted(t, "let x = 1; let f = fn(y) { y };", nil)
	x := declarationAt(t, result, 0)
	fn := functionAt(result, 1)
	param := result.Declarations[fn.Parameters[0]]
	for _, cells := range []map[ast.Symbol]uint64{
		{x.Symbol: 0},
		{x.Symbol: uint64(param)},
		{ast.Symbol{Name: "other"}: uint64(x.ID)},
	} {
		if _, err := result.Next.WithExecutedBindings(cells); err == nil {
			t.Fatalf("invalid runtime identities accepted: %v", cells)
		}
	}
}
