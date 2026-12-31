package engine

import (
	"monkey-go/src/compiler"
	"monkey-go/src/typecheck"
	"monkey-go/src/vm"
	"slices"
	"testing"
)

func TestEditIdentity(t *testing.T) {
	for _, route := range []string{"simple", "exactOnly"} {
		for _, reference := range []string{"matching", "conflicting", "unknown"} {
			t.Run(route+"/"+reference, func(t *testing.T) {
				checkEditIdentity(t, route == "exactOnly", reference)
			})
		}
	}
}

func identityRequest(exactOnly bool, expr string) EditRequest {
	files := map[string]string{"main.mk": expr}
	if exactOnly {
		files["main.mk"] = `import lib as l; ` + expr
		files["lib.mk"] = `const x=42; {"n":x}`
	}
	return EditRequest{Entry: "main.mk", Files: files}
}

func checkEditIdentity(t *testing.T, exactOnly bool, reference string) {
	t.Helper()
	var c EditChecker
	old := checkedEdit(t, &c, identityRequest(exactOnly, "42"))
	req := identityRequest(exactOnly, "true")
	current := checkedEdit(t, &c, req)
	if c.last == nil || c.last.exactOnly != exactOnly {
		t.Fatal("unexpected cache route")
	}
	refs := map[string]*typecheck.Result{"matching": current.Root, "conflicting": old.Root, "unknown": nil}
	c.last.root = refs[reference]
	fresh := checkedEdit(t, new(EditChecker), req)
	want := runEditIdentity(t, fresh)
	got := checkedEdit(t, &c, req)
	if reference == "matching" {
		assertIdentityHit(t, got, current)
	} else {
		assertIdentityFallback(t, got, fresh)
	}
	t.Run("probe", func(t *testing.T) { assertIdentityResult(t, got, want) })
	next := checkedEdit(t, &c, req)
	assertIdentityHit(t, next, got)
	t.Run("next", func(t *testing.T) { assertIdentityResult(t, next, want) })
}

func assertIdentityFallback(t *testing.T, got, fresh EditAnalysis) {
	t.Helper()
	if got.Identical || got.Work.Fallback != "damaged snapshot" {
		t.Errorf("expected damaged snapshot fallback: %+v", got.Work)
	}
	if len(got.Work.ReusedChecks) != 0 || !slices.Equal(got.Work.Checked, fresh.Work.Checked) {
		t.Errorf("expected full recheck: %+v", got.Work)
	}
}

func assertIdentityHit(t *testing.T, got, previous EditAnalysis) {
	t.Helper()
	if !got.Identical || got.Root != previous.Root {
		t.Errorf("expected identical root: %+v", got.Work)
	}
	if got.Work.Fallback != "" || len(got.Work.Checked) != 0 {
		t.Errorf("unexpected rebuild: %+v", got.Work)
	}
	if len(got.Work.ReusedChecks) != len(previous.Modules)+1 {
		t.Errorf("expected complete reuse: %+v", got.Work)
	}
}

func assertIdentityResult(t *testing.T, a EditAnalysis, want string) {
	t.Helper()
	if got := runEditIdentity(t, a); got != want {
		t.Errorf("compiled result %s, fresh checker %s", got, want)
	}
}

func runEditIdentity(t *testing.T, a EditAnalysis) string {
	t.Helper()
	var c compiler.Session
	program, reports := c.CompileWithModules(a.Root, a.Modules)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	result := vm.Run(program)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	return a.Root.Type.String() + ":" + result.Value.Inspect()
}
