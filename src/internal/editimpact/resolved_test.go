package editimpact_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/internal/editimpact"
	"slices"
	"testing"
)

func id(name string) editimpact.ID {
	return editimpact.ID{Module: "main.mk", Name: name}
}

func definitions(t *testing.T, src string) editimpact.Snapshot {
	t.Helper()
	root := engine.AnalyzeTypes("main.mk", src)
	if root.Next == nil || len(root.Diagnostics) != 0 {
		t.Fatalf("checking %s: %v", src, root.Diagnostics)
	}
	return editimpact.Project{
		Entry: "main.mk",
		Files: map[string]string{"main.mk": src},
		Root:  root,
	}.Definitions()
}

func wantUses(t *testing.T, defs editimpact.Snapshot, name string, want ...editimpact.ID) {
	t.Helper()
	d, ok := defs[id(name)]
	if !ok || d.Unknown {
		t.Fatalf("missing or unresolved %s: %+v", name, defs)
	}
	if !slices.Equal(d.Uses, want) {
		t.Errorf("%s uses %v, want %v", name, d.Uses, want)
	}
}

func TestStableDeclaration(t *testing.T) {
	const stable = `fn stable(x:i64)->i64 { x + 1 }`
	for _, prefix := range []string{"// comment\n", "fn extra()->i64 { 0 }\n"} {
		before := definitions(t, stable)
		after := definitions(t, prefix+stable)
		wantUses(t, before, "stable")
		wantUses(t, after, "stable")
		if reason := editimpact.Compare(before, after).Reasons[id("stable")]; reason != "" {
			t.Errorf("prefix %q affected stable: %s", prefix, reason)
		}
	}
}

func TestLexicalBindings(t *testing.T) {
	const users = `
fn local()->i64 { let value = 3; value }
fn param(value:i64)->i64 { value }
fn outer()->i64 { fn inner()->i64 { value() }; inner() }`
	before := definitions(t, `fn value()->i64 { 1 }`+users)
	after := definitions(t, `fn value()->i64 { 2 }`+users)
	wantUses(t, after, "local")
	wantUses(t, after, "param")
	wantUses(t, after, "outer", id("value"))
	if _, ok := after[id("inner")]; ok {
		t.Fatal("nested function escaped its enclosing definition")
	}
	got := editimpact.Compare(before, after)
	if got.Reasons[id("local")] != "" || got.Reasons[id("param")] != "" {
		t.Errorf("shadowed value affected users: %+v", got)
	}
	if !slices.Contains(got.Run, id("outer")) {
		t.Errorf("missing nested dependency: %+v", got)
	}
}

func TestRenameDeleteReadd(t *testing.T) {
	const base = "fn stable(x:i64)->i64 { x + 1 }\n"
	const old = base + `fn old()->i64 { 1 }`
	const fresh = base + `fn fresh()->i64 { 1 }`
	for _, tc := range []struct{ before, after, name, reason string }{
		{old, fresh, "old", "deleted"},
		{old, fresh, "fresh", "added"},
		{fresh, base, "fresh", "deleted"},
		{base, fresh, "fresh", "added"},
	} {
		got := editimpact.Compare(definitions(t, tc.before), definitions(t, tc.after))
		if got.Reasons[id(tc.name)] != tc.reason {
			t.Errorf("want %s %s: %+v", tc.name, tc.reason, got)
		}
	}
}

func TestMutualRecursion(t *testing.T) {
	const odd = `
fn odd(n:i64)->Bool { if n==0 { false } else { even(n-1) } }`
	before := definitions(t, `fn even(n:i64)->Bool { if n==0 { true } else { odd(n-1) } }`+odd)
	after := definitions(t, `fn even(n:i64)->Bool { if n==0 { true } else { odd(n-2) } }`+odd)
	wantUses(t, after, "even", id("odd"))
	wantUses(t, after, "odd", id("even"))
	got := editimpact.Compare(before, after)
	if got.Reasons[id("even")] != "body changed" {
		t.Fatalf("expected recursive body edit: %+v", got)
	}
	if !slices.Contains(got.Run, id("even")) || !slices.Contains(got.Run, id("odd")) {
		t.Fatalf("incomplete recursive impact: %+v", got)
	}
}

func TestPublicSignatureEdit(t *testing.T) {
	const caller = "\nfn caller()->i64 { value(); 0 }"
	before := definitions(t, `export fn value()->i64 { 1 }`+caller)
	after := definitions(t, `export fn value()->Bool { true }`+caller)
	got := editimpact.Compare(before, after)
	if got.Reasons[id("value")] != "signature changed" || !slices.Contains(got.Check, id("caller")) {
		t.Fatalf("expected signature edit to recheck caller: %+v", got)
	}
}

func TestConstantEdit(t *testing.T) {
	const reader = "\nfn read()->i64 { value }"
	before := definitions(t, `const value = 1;`+reader)
	after := definitions(t, `const value = 2;`+reader)
	wantUses(t, after, "read", id("value"))
	got := editimpact.Compare(before, after)
	if after[id("value")].Kind != "constant" || got.Reasons[id("value")] != "body changed" {
		t.Fatalf("expected constant body edit: %+v", got)
	}
	if !slices.Contains(got.Check, id("read")) {
		t.Fatalf("expected constant edit to recheck read: %+v", got)
	}
}
