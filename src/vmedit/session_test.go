package vmedit

import (
	"slices"
	"strings"
	"testing"
)

func compareEdit(t *testing.T, session *EditSession, files map[string]string) EditResult {
	t.Helper()
	want := referenceEdit(t, files)
	r := session.Run(EditRequest{Entry: "main.mk", Files: files})
	if got := observeEdit(r.Type, r.Value, r.Diagnostics); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	return r
}

func TestEditReplay(t *testing.T) {
	var session EditSession
	for _, step := range editSequence() {
		t.Run(step.name, func(t *testing.T) {
			before := session.program
			r := compareEdit(t, &session, step.files)
			t.Logf("%+v", r.Stats)
			if len(r.Diagnostics) > 0 && session.program != before {
				t.Fatal("failure committed")
			}
		})
	}
}

func TestEditIndependentReuse(t *testing.T) {
	for _, edit := range []string{"none", "comment", "leaf", "shared"} {
		t.Run(edit, func(t *testing.T) {
			var s EditSession
			compareEdit(t, &s, editProject("none"))
			stats := compareEdit(t, &s, editProject(edit)).Stats
			checks := map[string]int{"none": 5, "comment": 4, "leaf": 4, "shared": 4}
			code := map[string]int{"none": 5, "comment": 4, "leaf": 1, "shared": 0}
			if len(stats.ReusedChecks) != checks[edit] || len(stats.ReusedCode) != code[edit] {
				t.Fatal(stats)
			}
			if len(stats.Compiled)+len(stats.ReusedCode) != 5 || len(stats.Checked)+len(stats.ReusedChecks) != 5 {
				t.Fatal(stats)
			}
		})
	}
}

func TestEditFreshState(t *testing.T) {
	files := map[string]string{
		"main.mk": `import lib as a; let mut n=1; n=n+1; a.next()+n`,
		"lib.mk":  `let mut n=39; fn next()->i64 { n=n+1; n }; {"next":next}`,
	}
	var s EditSession
	for i := range 3 {
		r := compareEdit(t, &s, files)
		if r.Value != "42" {
			t.Fatal(r)
		}
		if i > 0 && len(r.Stats.ReusedCode) != 2 {
			t.Fatal(r)
		}
	}
}

func TestEditGraphReplacement(t *testing.T) {
	var s EditSession
	files := editProject("none")
	compareEdit(t, &s, files)
	delete(files, "leaf.mk")
	missing := compareEdit(t, &s, files)
	if len(missing.Diagnostics) == 0 {
		t.Fatal("missing dependency accepted")
	}
	files["leaf.mk"] = `import left as l; fn scale(x:i64)->i64 {l.value(x)}; {"scale":scale}`
	if len(compareEdit(t, &s, files).Diagnostics) == 0 {
		t.Fatal("cycle accepted")
	}
	files["main.mk"] = `import right as r; r.value(10)`
	removed := compareEdit(t, &s, files)
	if removed.Value != "11" || len(s.program.Modules) != 2 {
		t.Fatal(removed)
	}
	compareEdit(t, &s, editProject("none"))
}

func TestEditSignatureAndOrder(t *testing.T) {
	var s EditSession
	files := editProject("none")
	compareEdit(t, &s, files)
	files["shared.mk"] = strings.Replace(files["shared.mk"], `"bump":bump,"offset":offset`, `"offset":offset,"bump":bump`, 1)
	order := compareEdit(t, &s, files)
	if !slices.Contains(order.Stats.Checked, "right.mk") {
		t.Fatal(order.Stats)
	}
	files["shared.mk"] = editProject("public")["shared.mk"]
	files["right.mk"] = strings.Replace(files["right.mk"], "s.offset(x)", `s.offset("x")`, 1)
	r := compareEdit(t, &s, files)
	if r.Value != "22" || !slices.Contains(r.Stats.Checked, "left.mk") {
		t.Fatal(r)
	}
}

func TestEditRuntimePosition(t *testing.T) {
	var s EditSession
	files := editProject("none")
	base := compareEdit(t, &s, files)
	prior := s.program
	files["leaf.mk"] = `fn scale(x:i64)->i64 { x / (x-x) }; {"scale":scale}`
	for line := 1; line <= 2; line++ {
		r := compareEdit(t, &s, files)
		if prior != s.program {
			t.Fatal("runtime error replaced the last successful program")
		}
		if len(r.Diagnostics) == 0 || r.Diagnostics[0].Span.Start.Line != line {
			t.Fatal(r)
		}
		files["leaf.mk"] = "// moved\n" + files["leaf.mk"]
	}
	fixed := compareEdit(t, &s, editProject("none"))
	if fixed.Value != base.Value || len(fixed.Stats.ReusedCode) != 5 {
		t.Fatal(fixed)
	}
}

func TestEditImageInvalidation(t *testing.T) {
	var s EditSession
	files := editProject("none")
	compareEdit(t, &s, files)
	s.program.Code[0]++
	r := compareEdit(t, &s, files)
	if len(r.Stats.Compiled) != 5 || len(r.Stats.ReusedChecks) != 5 {
		t.Fatal(r.Stats)
	}
	s.program.Version++
	if len(compareEdit(t, &s, files).Stats.Compiled) != 5 {
		t.Fatal("bad version accepted")
	}
	r = s.Run(EditRequest{Entry: "main.mk", Files: files, Configuration: "different"})
	if r.Value != "32" {
		t.Fatal(r)
	}
	if len(r.Stats.Checked) != 5 || len(r.Stats.Compiled) != 5 {
		t.Fatal(r)
	}
}
