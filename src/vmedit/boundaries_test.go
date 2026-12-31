package vmedit

import "testing"

func TestEditEmptyEntry(t *testing.T) {
	var s EditSession
	for _, text := range []string{"42", "// empty", "// empty", "", "42"} {
		r := compareEdit(t, &s, map[string]string{"main.mk": text})
		if r.Type == "" || len(r.Diagnostics) != 0 {
			t.Fatal(r)
		}
	}
}

func TestEditDisplay(t *testing.T) {
	var s EditSession
	for _, text := range []string{`struct P{x:i64}; P{x:42}`, `import lib as l; l`} {
		files := map[string]string{"main.mk": text, "lib.mk": `{"n":42}`}
		compareEdit(t, &s, files)
		compareEdit(t, &s, files)
	}
}

func TestEditParseFailure(t *testing.T) {
	var s EditSession
	files := map[string]string{"main.mk": `import lib as l; l.f()`, "lib.mk": `fn (`}
	r := compareEdit(t, &s, files)
	_, full := runReferenceEdit(t, files)
	if len(r.Diagnostics) == 0 {
		t.Fatal("malformed import was accepted")
	}
	if len(r.Stats.Checked) != 1 || full.Checked != 1 {
		t.Fatal(r.Stats, full)
	}
}

func TestEditQueuedClosure(t *testing.T) {
	var s EditSession
	files := map[string]string{
		"a.mk":    `fn f(n:i64)->i64 { let add=fn(x:i64)->i64 { n+x }; add(1) }; {"f":f}`,
		"main.mk": `import a as a; import b as b; a.f(40)+b.g(1)`,
		"b.mk":    `fn g(n:i64)->i64 { n }; {"g":g}`,
	}
	if r := compareEdit(t, &s, files); r.Value != "42" {
		t.Fatal(r)
	}
	files["b.mk"] = "fn fresh(n:i64)->i64 { n+2 }\n" + `fn g(n:i64)->i64 { fresh(n) }; {"g":g}`
	r := compareEdit(t, &s, files)
	if r.Value != "44" || len(r.Stats.ReusedCode) != 1 {
		t.Fatal(r)
	}
	files["b.mk"] = "// moved\n" + `fn g(n:i64)->i64 { n/(n-n) }; {"g":g}`
	r = compareEdit(t, &s, files)
	if len(r.Diagnostics) == 0 || r.Diagnostics[0].Span.Start.Line != 2 {
		t.Fatal(r)
	}
}
