package engine

import (
	"monkey-go/src/fileio"
	"testing"
)

type editSources map[string]string

func (s editSources) ReadText(name string) (string, fileio.Failure) {
	if text, ok := s[name]; ok {
		return text, ""
	}
	return "", fileio.NotFound
}

func editOptions(files map[string]string) ModuleOptions {
	return ModuleOptions{Entry: "main.mk", Source: editSources(files)}
}

// Both branches use bump, but only the last import calls offset. This lets
// the public edit fail after analysis has read every dependency.
func editProject(edit string) map[string]string {
	const comment = "// Leading comment.\n"
	bump := `fn bump(x:i64)->i64 { x + 1 }`
	offset := `fn offset(x:i64)->i64 { x }`
	scale := `fn scale(x:i64)->i64 { x * 2 }`
	files := map[string]string{
		"main.mk": `import left as l;
import right as r;
fn total(x:i64)->i64 { l.value(x) + r.value(x) }
total(10)`,
		"left.mk": `import shared as s;
import leaf as f;
fn value(x:i64)->i64 { s.bump(f.scale(x)) }
{"value":value}`,
		"right.mk": `import shared as s;
fn value(x:i64)->i64 { s.bump(s.offset(x)) }
{"value":value}`,
	}
	switch edit {
	case "none":
	case "comment":
		files["main.mk"] = comment + files["main.mk"]
	case "leaf":
		scale = `fn scale(x:i64)->i64 { x * 3 }`
	case "shared":
		bump = `fn bump(x:i64)->i64 { x + 2 }`
	case "public", "shifted":
		offset = `fn offset(x:String)->i64 { 0 }`
		if edit == "shifted" {
			files["right.mk"] = comment + files["right.mk"]
		}
	default:
		panic("unknown project edit: " + edit)
	}
	files["shared.mk"] = bump + "\n" + offset + `
fn stable(x:i64)->i64 { x - 1 }
{"bump":bump,"offset":offset}`
	files["leaf.mk"] = scale + `
fn stable(x:i64)->i64 { x - 1 }
{"scale":scale}`
	return files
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
