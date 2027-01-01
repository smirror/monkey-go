// Package editfixture supplies the shared full-build and VM edit test project.
package editfixture

import "monkey-go/src/fileio"

type Sources map[string]string

func (s Sources) ReadText(name string) (string, fileio.Failure) {
	if text, ok := s[name]; ok {
		return text, ""
	}
	return "", fileio.NotFound
}

// Both branches use bump, but only the last import calls offset. This lets
// the public edit fail after analysis has read every dependency.
func Project(edit string) map[string]string {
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
