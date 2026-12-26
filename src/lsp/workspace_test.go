package lsp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func project(t *testing.T) *workspace {
	t.Helper()
	r, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return &workspace{r, make(map[string]*document)}
}

func (w *workspace) add(name, text string) *document {
	d := &document{name: name, uri: w.uri(name), text: text, version: 1}
	w.open[name] = d
	w.refresh(name)
	return d
}

func noProblems(t *testing.T, docs ...*document) {
	t.Helper()
	for _, d := range docs {
		if got := d.diagnostics().Diagnostics; len(got) > 0 {
			t.Fatal(d.name, got)
		}
	}
}

func TestOpenOverlay(t *testing.T) {
	w := project(t)
	const lib = `struct Line { n:i64 }
fn total(line:Line){line.n}
{"Line":Line,"sum":total}`
	if err := w.root.WriteFile("lib.mk", []byte(lib), 0600); err != nil {
		t.Fatal(err)
	}
	main := w.add("main.mk", `let a=import("lib.mk");a.sum(a.Line{n:42})`)
	noProblems(t, main)
	site := main.symbolAt(strings.Index(main.text, "sum"))
	if site.detail != "sum: fn(Line)->i64" {
		t.Fatal(site)
	}
	if loc := w.definition(site); loc == nil || loc.URI != w.uri("lib.mk") {
		t.Fatal(loc)
	}
	mod := w.add("lib.mk", "\r\n"+lib)
	noProblems(t, main, mod)
	checkOverlaySites(t, w, main)
}

func checkOverlaySites(t *testing.T, w *workspace, main *document) {
	t.Helper()
	typeSite := main.symbolAt(strings.Index(main.text, "Line"))
	if loc := w.definition(typeSite); loc == nil || loc.Range.Start != (position{1, 7}) {
		t.Fatal(typeSite, loc)
	}
	loc := w.definition(main.symbolAt(strings.Index(main.text, "sum")))
	if loc == nil || loc.Range.Start != (position{2, 3}) {
		t.Fatal(loc)
	}
}

func TestMissingAndBrokenDependencies(t *testing.T) {
	w := project(t)
	other := w.add("other.mk", "42")
	snapshot := other.result
	main := w.add("main.mk", `let m=import("middle.mk");m.x`)
	mid := w.add("middle.mk", `let a=import("base.mk");{"x":a.x}`)
	if len(main.result.Diagnostics) == 0 {
		t.Fatal("missing import accepted")
	}
	base := w.add("base.mk", `{"x":42}`)
	noProblems(t, main, mid, base)
	base.text = "let x:i64=\"oops\";{\"x\":x}"
	if len(w.refresh(base.name)) != 3 || other.result != snapshot {
		t.Fatal("wrong invalidation")
	}
	checkDependencyError(t, main)
	delete(w.open, base.name)
	w.refresh(base.name)
	if !strings.Contains(main.diagnostics().Diagnostics[0].Message, "not_found") {
		t.Fatal(main.diagnostics())
	}
}

func checkDependencyError(t *testing.T, main *document) {
	t.Helper()
	p := main.diagnostics().Diagnostics
	if len(p) != 1 || !strings.Contains(p[0].Message, "base.mk:1:") {
		t.Fatal(p)
	}
	if p[0].Range.Start != (position{0, 6}) {
		t.Fatal(p)
	}
	if main.symbolAt(4).detail != "" {
		t.Fatal("stale hover after broken import")
	}
}

func TestIncompleteMember(t *testing.T) {
	w := project(t)
	mod := w.add("lib.mk", `struct S { n:i64 }; let hidden=0;{"S":S,"y":true}`)
	main := w.add("main.mk", `let m=import("lib.mk");m.y`)
	noProblems(t, main, mod)
	want := []completion{{"S", "type S"}, {"y", "y: Bool"}}
	for _, suffix := range []string{"m.", "m.y", "m.missing"} {
		main.text = `let m=import("lib.mk");` + suffix
		w.refresh(main.name)
		noProblems(t, mod)
		if got := w.complete(main, len(main.text)); !slices.Equal(got, want) {
			t.Fatal(suffix, got)
		}
	}
	main.text = `let m=import("lib.mk");m.`
	w.refresh(main.name)
	mod.text = `{"z":42}`
	w.refresh(mod.name)
	if got := w.complete(main, len(main.text)); !slices.Equal(got, []completion{{"z", "z: i64"}}) {
		t.Fatal(got)
	}
}

func TestLexicalBindings(t *testing.T) {
	w := project(t)
	d := w.add("main.mk", `let x=1;fn f(x:String){x};x`)
	noProblems(t, d)
	for _, tc := range []struct {
		at, definition int
		detail         string
	}{{4, 4, "x: i64"}, {strings.LastIndex(d.text, "x"), 4, "x: i64"}, {strings.Index(d.text, "{x") + 1, strings.Index(d.text, "x:"), "x: String"}} {
		got := d.symbolAt(tc.at)
		if got.detail != tc.detail || got.definition.Start.Offset != tc.definition {
			t.Fatal(got, tc)
		}
	}
	if bad := w.definition(d.symbolAt(0)); bad != nil {
		t.Fatal(bad)
	}
}

func TestMemberCompletionBoundaries(t *testing.T) {
	w := project(t)
	for _, text := range []string{"", "missing.", "let x=1;x.", "let m=;", `struct C{x:i64};let c=C{x:42};c.x.`, `"m."`, "m // x.", "42."} {
		d := w.add("entry.mk", text)
		if got := w.complete(d, len(text)); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	record := w.add("entry.mk", `struct C{x:i64};let c=C{x:42};c.`)
	if got := w.complete(record, len(record.text)); !slices.Equal(got, []completion{{"x", "i64"}}) {
		t.Fatal(got)
	}
	d := w.add("entry.mk", `let m=import("std:time");m.utc`)
	noProblems(t, d)
	if loc := w.definition(d.symbolAt(strings.Index(d.text, "utc"))); loc != nil {
		t.Fatal(loc)
	}
}

func TestURIGrant(t *testing.T) {
	w := project(t)
	const name = "桜 #1.mk"
	uri := w.uri(name)
	if logicalName(w.root, uri) != name || !strings.Contains(uri, "%23") {
		t.Fatal(uri)
	}
	outside := fileURI(filepath.Join(w.root.Name(), "..", "outside.mk"))
	for _, bad := range []string{outside, uri + "#part", uri + "?file", uri + ".txt", "file:opaque", "file://elsewhere/lib.mk", "http://example.invalid/file.mk", "file:///%00.mk", "file:///%zz"} {
		if got := logicalName(w.root, bad); got != "" {
			t.Fatal(bad, got)
		}
	}
}

func TestIncompleteMemberInBlock(t *testing.T) {
	w := project(t)
	for _, source := range []string{
		`let s=import("std:test");fn f(){s.}`,
		`let s=import("std:test");s.a;let later=`,
	} {
		d := w.add("main.mk", source)
		if got := w.complete(d, strings.Index(source, "s.")+2); len(got) != 2 || got[0].Label != "assert" {
			t.Fatal(source, got)
		}
	}
}

func TestFieldHover(t *testing.T) {
	w := project(t)
	d := w.add("main.mk", `struct C{x:i64};let c=C{x:42};c.x`)
	noProblems(t, d)
	if got := d.symbolAt(len(d.text) - 1); got.detail != "x: i64" {
		t.Fatal(got)
	}
}

func TestUnionHoverAsAnnotation(t *testing.T) {
	for _, tc := range []struct{ value, want string }{
		{"[42][0]", "x: None | i64"},
		{"[fn(a:i64){a}][0]", "x: None | (fn(i64)->i64)"},
		{"fn(a:i64){[42][a]}", "x: fn(i64)->None | i64"},
		{"some([42][0])", "x: Option<None | i64>"},
	} {
		w := project(t)
		d := w.add("main.mk", "let x = "+tc.value)
		noProblems(t, d)
		detail := d.symbolAt(4).detail
		if detail != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.value, detail, tc.want)
		}
		noProblems(t, w.add("annotation.mk", "let "+detail+" = "+tc.value))
	}
}

func TestLeadingZeroInteger(t *testing.T) {
	w := project(t)
	d := w.add("main.mk", `("🌱", -0_10)`)
	got := d.diagnostics().Diagnostics
	if len(got) != 1 {
		t.Fatal(got)
	}
	want := extent{position{0, 8}, position{0, 12}}
	if got[0].Severity != 1 || got[0].Range != want {
		t.Fatalf("want syntax error at %v, got %+v", want, got[0])
	}
	noProblems(t, w.add("main.mk", `("🌱", -0o10)`))
}

func TestNonePatternWarning(t *testing.T) {
	w := project(t)
	d := w.add("main.mk", "match some(1) { none => 0 }\nmatch [1][0] { none => 1 }")
	got := d.diagnostics().Diagnostics
	if len(got) != 2 {
		t.Fatal(got)
	}
	for i, start := range []int{16, 15} {
		want := extent{position{i, start}, position{i, start + 4}}
		if got[i].Severity != 2 || got[i].Range != want {
			t.Fatalf("want warning at %v, got %+v", want, got[i])
		}
		if !strings.Contains(got[i].Message, "'None'") {
			t.Fatalf("missing 'None' suggestion in %q", got[i].Message)
		}
	}
	if d.symbolAt(16).detail == "" {
		t.Fatal("a warning must not disable hover")
	}
	noProblems(t, w.add("main.mk", "match some(1) { Some(x) => x, None => 0 }"))
}

func TestTypedSelfWarning(t *testing.T) {
	w := project(t)
	const decl = "struct Pt { x: i64 }\nimpl Pt { /*🌱*/ get("
	d := w.add("main.mk", decl+"self: Pt) { self.x } }")
	got := d.diagnostics().Diagnostics
	if len(got) != 1 {
		t.Fatal(got)
	}
	want := extent{position{1, 21}, position{1, 25}}
	if got[0].Severity != 2 || got[0].Range != want {
		t.Fatalf("want warning at %v, got %+v", want, got[0])
	}
	noProblems(t, w.add("main.mk", decl+"self) { self.x } }"))
	noProblems(t, w.add("main.mk", decl+"p: Pt) { p.x } }"))
}
