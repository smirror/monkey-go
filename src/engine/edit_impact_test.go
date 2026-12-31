package engine

import (
	"monkey-go/src/internal/editimpact"
	"slices"
	"testing"
)

func TestEditImpact(t *testing.T) {
	before := rebuild(t, editProject("none"), nil)
	for _, mode := range []string{"module", "definition"} {
		base := before.snapshot(mode)
		for _, edit := range []string{"none", "comment", "leaf", "shared"} {
			t.Run(mode+"/"+edit, func(t *testing.T) {
				after := rebuild(t, editProject(edit), nil).snapshot(mode)
				got := editimpact.Compare(base, after)
				t.Logf("units=%d impact=%+v", len(after), got)
				checkEditImpact(t, got, mode, edit)
			})
		}
	}
}

func checkEditImpact(t *testing.T, got editimpact.Impact, mode, edit string) {
	t.Helper()
	if edit == "none" || edit == "comment" {
		if len(got.Reasons) != 0 {
			t.Fatal("unexpected semantic change")
		}
		return
	}
	if len(got.Check) != 1 || got.Check[0].Module != edit+".mk" {
		t.Fatalf("recheck: %v", got.Check)
	}
	checkEditCallers(t, got.Run, mode, edit)
}

func checkEditCallers(t *testing.T, run []editimpact.ID, mode, edit string) {
	t.Helper()
	for _, mod := range []string{"left.mk", "right.mk", "main.mk"} {
		id := editimpact.ID{Module: mod}
		if mode == "definition" {
			id.Name = "value"
		}
		if mod == "main.mk" && mode == "definition" {
			id.Name = "total"
		}
		if slices.Contains(run, id) != (mod != "right.mk" || edit == "shared") {
			t.Errorf("unexpected affected callers: %v", run)
		}
	}
}
