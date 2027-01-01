package engine

import (
	"slices"
	"testing"
)

func checkedEdit(t *testing.T, c *EditChecker, req EditRequest) EditAnalysis {
	t.Helper()
	a := c.Check(req)
	if len(a.Diagnostics) != 0 {
		t.Fatal(a.Diagnostics)
	}
	return a
}

func TestEditCheckerKey(t *testing.T) {
	req := EditRequest{Entry: "main.mk", Files: editProject("none")}
	for name, damage := range map[string]func(*editImage){
		"compiler":   func(i *editImage) { i.key.compiler++ },
		"encoding":   func(i *editImage) { i.key.encoding++ },
		"library":    func(i *editImage) { i.key.library++ },
		"target":     func(i *editImage) { i.key.target = "other" },
		"profile":    func(i *editImage) { i.key.configuration = "other" },
		"source":     func(i *editImage) { i.units["left.mk"].text += " " },
		"dependency": func(i *editImage) { i.units["left.mk"].imports = nil },
		"unknown":    func(i *editImage) { i.units["main.mk"].imports[0].layout = nil },
		"module":     func(i *editImage) { delete(i.units, "leaf.mk") },
		"analysis":   func(i *editImage) { i.root = nil },
	} {
		t.Run(name, func(t *testing.T) {
			var c EditChecker
			checkedEdit(t, &c, req)
			damage(c.last)
			a := checkedEdit(t, &c, req)
			if a.Work.Fallback == "" {
				t.Fatal("missing invalidation reason")
			}
			if len(a.Work.Checked) != 5 || a.Identical {
				t.Fatal(a.Work)
			}
		})
	}
}

func TestEditCheckerBodyAndRecovery(t *testing.T) {
	var c EditChecker
	req := EditRequest{Entry: "main.mk", Files: editProject("none")}
	base := checkedEdit(t, &c, req)
	req.Files = editProject("leaf")
	edited := checkedEdit(t, &c, req)
	if edited.Root != base.Root || !slices.Equal(edited.Work.Checked, []string{"leaf.mk"}) {
		t.Fatal(edited.Work)
	}
	if edited.Work.Misses["leaf.mk"] != "source changed" || len(edited.Work.ReusedChecks) != 4 {
		t.Fatal(edited.Work)
	}
	saved := c.last
	bad := c.Check(EditRequest{Entry: "main.mk", Files: editProject("public")})
	if len(bad.Diagnostics) == 0 || saved != c.last {
		t.Fatal("failed check committed")
	}
	if !checkedEdit(t, &c, req).Identical {
		t.Fatal("lost previous successful snapshot")
	}
}

func TestEditCheckerUnknownSurface(t *testing.T) {
	req := EditRequest{Entry: "main.mk", Files: map[string]string{"main.mk": `import lib as l; l.n`, "lib.mk": `const x=42; {"n":x}`}}
	var c EditChecker
	checkedEdit(t, &c, req)
	req.Files["lib.mk"] = `const x=43; {"n":x}`
	if a := checkedEdit(t, &c, req); len(a.Work.Checked) != 2 || a.Work.Fallback == "" {
		t.Fatal(a.Work)
	}
	req.Files["main.mk"] = `let twice=macro(x){x+x};twice(2)`
	if checkedEdit(t, &c, req).Cacheable || c.last != nil {
		t.Fatal("retained expanded input")
	}
}
