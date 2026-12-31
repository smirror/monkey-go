package engine

import (
	"monkey-go/src/internal/editimpact"
	"slices"
	"testing"
)

func TestEditSwappedImports(t *testing.T) {
	project := func(imports string) editBuild {
		return rebuild(t, map[string]string{
			"main.mk": imports + `fn result()->i64 { x.f()-y.f() }; result()`,
			"a.mk":    `fn f()->i64 { 8 }; {"f":f}`,
			"b.mk":    `fn f()->i64 { 3 }; {"f":f}`,
		}, nil)
	}
	a := project(`import a as x; import b as y;`)
	b := project(`import b as x; import a as y;`)
	if a.result != "i64:5" || b.result != "i64:-5" {
		t.Fatal(a.result, b.result)
	}
	impact := editimpact.Compare(a.project.Definitions(), b.project.Definitions())
	if !slices.Contains(impact.Run, editimpact.ID{Module: "main.mk", Name: "result"}) {
		t.Fatal(impact)
	}
}

func TestEditConservative(t *testing.T) {
	for _, tc := range []struct{ name, src, dep string }{
		{"aliased export", `import lib as l; fn use()->i64 { l.f() }; use()`, `fn f()->i64 { 1 }; fn g()->i64 { 2 }; {"f":g}`},
		{"mutable state", `let mut n=0; fn write(){n=3}; fn read()->i64 {n}; write(); read()`, ""},
		{"type export", `import lib as l; 42`, `struct Box { x:i64 }; {"Box":Box}`},
		{"macro", `let twice=macro(x){x+x}; fn f()->i64 {twice(2)}; f()`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"main.mk": tc.src, "lib.mk": tc.dep}
			p := rebuild(t, files, nil).project
			if p.Root == nil {
				t.Fatal("invalid fixture")
			}
			assertFullInvalidation(t, p.ByModule())
			assertFullInvalidation(t, p.Definitions())
		})
	}
}

func assertFullInvalidation(t *testing.T, s editimpact.Snapshot) {
	t.Helper()
	got := editimpact.Compare(s, s)
	if len(got.Check) != len(s) || len(got.Run) != len(s) {
		t.Fatalf("incomplete graph marked safe: %+v", got)
	}
}

func TestEditGeneric(t *testing.T) {
	files := map[string]string{"main.mk": `fn id<T>(x:T)->T {x}; id(7)`}
	b := rebuild(t, files, nil)
	if b.result != "i64:7" {
		t.Fatal(b.result)
	}
	defs := b.project.Definitions()
	if defs[editimpact.ID{Module: "main.mk", Name: "id"}].Kind != "specialization" {
		t.Fatal(defs)
	}
}
