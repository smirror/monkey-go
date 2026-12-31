package engine

import (
	"monkey-go/src/internal/editfixture"
	"testing"
)

func editOptions(files map[string]string) ModuleOptions {
	return ModuleOptions{Entry: "main.mk", Source: editfixture.Sources(files)}
}

func editProject(edit string) map[string]string {
	return editfixture.Project(edit)
}

var editResults = map[string]string{
	"none": "i64:32", "comment": "i64:32", "leaf": "i64:42", "shared": "i64:34",
	"public":  "type:right.mk:2:40:cannot assign i64 to String",
	"shifted": "type:right.mk:3:40:cannot assign i64 to String",
}

func TestEditProject(t *testing.T) {
	for edit, want := range editResults {
		t.Run(edit, func(t *testing.T) {
			files := editProject(edit)
			plain := rebuild(t, files, nil)
			if plain.result != want {
				t.Fatalf("unmeasured: %s, want %s", plain.result, want)
			}
			for _, bytes := range []bool{false, true} {
				m := newEditMeter(bytes)
				got := rebuild(t, files, m)
				if got.result != plain.result || got.images != plain.images {
					t.Fatalf("measured: %s, %d images", got.result, got.images)
				}
				checkEditCounts(t, m, got.images)
			}
		})
	}
}

func checkEditCounts(t *testing.T, m *editMeter, images int) {
	t.Helper()
	for _, phase := range []string{"load", "parse", "check"} {
		if len(m.units[phase]) != 5 {
			t.Fatalf("%s: %v", phase, m.units[phase])
		}
	}
	if images != 0 && images != 5 {
		t.Fatalf("unexpected image units: %d", images)
	}
	for _, phase := range []string{"compile", "startup"} {
		if (m.units[phase] == nil) != (images == 0) {
			t.Fatalf("unexpected %s: %v", phase, m.units)
		}
	}
}
