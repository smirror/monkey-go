package compiler_test

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"monkey-go/src/vm"
	"reflect"
	"strings"
	"testing"
)

func (files checkedSources) session() *engine.TypeSession {
	return engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: files})
}

func pinEditModule(t *testing.T, session *engine.TypeSession, path string) {
	t.Helper()
	if result := session.AnalyzeModule(path); result.Next == nil || len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
}

func editAnalysis(t *testing.T, base *engine.TypeSession, source string) (*typecheck.Result, []compiler.ModuleSource) {
	t.Helper()
	session := base.Fork()
	checked := session.Analyze("entry.mk", source)
	if checked.Next == nil || len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	return checked, session.CheckedModules()
}

type editFixture struct {
	files checkedSources
	cache compiler.EditCache
}

func (f *editFixture) checkEdit(t *testing.T, checked *typecheck.Result, sources []compiler.ModuleSource, hits int) *bytecode.Program {
	t.Helper()
	p, n, reports := f.cache.Compile(checked, sources)
	if len(reports) != 0 || n != hits {
		t.Fatalf("hits=%d want %d, diagnostics=%v", n, hits, reports)
	}
	fresh, errors := new(compiler.Session).CompileWithModules(checked, sources)
	if len(errors) != 0 || !reflect.DeepEqual(p, fresh) {
		t.Fatalf("cached program differs from fresh compilation: %v", errors)
	}
	return p
}

func (f *editFixture) compare(t *testing.T, base *engine.TypeSession, source string, hits int) *bytecode.Program {
	t.Helper()
	checked, units := editAnalysis(t, base, source)
	p := f.checkEdit(t, checked, units, hits)
	got := vm.Run(p)
	want := engine.NewSession(engine.Options{Typed: true, Modules: engine.ModuleOptions{Source: f.files}}).Execute("entry.mk", source)
	if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
		t.Fatal(got.Diagnostics, want.Diagnostics)
	}
	assertSameValue(t, got.Value, want.Value)
	return p
}

func TestEditCachePrefix(t *testing.T) {
	files := checkedSources{
		"base.mk":  `let n=40;fn add(x:i64)->i64{n+x};{"add":add}`,
		"outer.mk": `import base as b;let text="obsolete";let x=b.add(1);{"x":x}`,
	}
	base := files.session()
	pinEditModule(t, base, "base.mk")
	old := base.Fork()
	pinEditModule(t, old, "outer.mk")
	f := editFixture{files: files}
	first := f.compare(t, old, `import outer as m;"old entry";m.x+1`, 0)
	size := int(first.Modules[1].End) * bytecode.InstructionWidth
	if f.cache.RetainedBytes() != size {
		t.Fatal(f.cache.RetainedBytes(), size)
	}
	f.compare(t, old, "\nimport outer as m;m.x+3", 2)
	files["outer.mk"] = `import base as b;fn get()->i64{b.add(2)};{"get":get}`
	f.compare(t, base, `import outer as m;m.get()`, 1)
	f.compare(t, base, `import base as m;m.add(7)`, 1)
	if got := vm.Run(first); len(got.Diagnostics) != 0 || got.Value.Inspect() != "42" {
		t.Fatal(got)
	}
	f.cache.Reset()
	if f.cache.RetainedBytes() != 0 {
		t.Fatal("retained code after reset")
	}
	f.compare(t, base, `import base as m;m.add(2)`, 0)
}

func TestEditCacheIdentity(t *testing.T) {
	files := checkedSources{"m.mk": `{"n":42}`}
	const source = `import m as m;m.n`
	checked, units := editAnalysis(t, files.session(), source)
	otherChecked, other := editAnalysis(t, files.session(), source)
	f := editFixture{files: files}
	f.checkEdit(t, checked, units, 0)
	changed := []compiler.ModuleSource{{Layout: units[0].Layout, Checked: other[0].Checked}}
	f.checkEdit(t, checked, changed, 0)
	f.checkEdit(t, otherChecked, other, 0)
}

func TestEditCacheFailedBuild(t *testing.T) {
	files := checkedSources{"m.mk": `{"n":42}`}
	checked, units := editAnalysis(t, files.session(), `import m as m;m.n`)
	f := editFixture{files: files}
	f.checkEdit(t, checked, units, 0)
	before := f.cache
	rejectOversizedEntry(t, &f.cache, units)
	rejectMissingSnapshots(t, &f.cache, checked)
	if f.cache != before {
		t.Fatal("failure replaced checkpoint")
	}
	f.checkEdit(t, checked, units, 1)
	f.checkEdit(t, engine.AnalyzeTypes("entry.mk", "42"), nil, 0)
	if f.cache.RetainedBytes() != 0 {
		t.Fatal("retained removed modules")
	}
}

func rejectOversizedEntry(t *testing.T, cache *compiler.EditCache, units []compiler.ModuleSource) {
	t.Helper()
	bad := engine.AnalyzeTypes("entry.mk", "["+strings.Repeat("1,", bytecode.MaxStack)+"1;]")
	if bad.Next == nil || len(bad.Diagnostics) != 0 {
		t.Fatal(bad.Diagnostics)
	}
	p, n, d := cache.Compile(bad, units)
	if n != 1 {
		t.Fatalf("hits=%d want 1", n)
	}
	if p != nil || len(d) == 0 {
		t.Fatal(n, d)
	}
}

func rejectMissingSnapshots(t *testing.T, cache *compiler.EditCache, checked *typecheck.Result) {
	t.Helper()
	if _, _, d := cache.Compile(nil, nil); len(d) == 0 {
		t.Fatal("nil entry accepted")
	}
	if _, _, d := cache.Compile(checked, []compiler.ModuleSource{{}}); len(d) == 0 {
		t.Fatal("nil module accepted")
	}
}

func TestEditCacheGenericBoundary(t *testing.T) {
	files := checkedSources{"base.mk": `{"n":42}`, "poly.mk": `import base as b;fn id<T>(x:T)->T{x};{"id":id,"n":b.n}`}
	base := files.session()
	pinEditModule(t, base, "poly.mk")
	f := editFixture{files: files}
	f.compare(t, base, `import poly as m;m.id(m.n)`, 0)
	f.compare(t, base, `import poly as m;m.id(true)`, 1)
}

func TestEditCacheEntryWitnesses(t *testing.T) {
	files := checkedSources{"reader.mk": `interface Reader{read(self)->i64};struct P{x:i64};impl P:Reader{read(self){self.x}};{"P":P,"Reader":Reader}`}
	base := files.session()
	pinEditModule(t, base, "reader.mk")
	f := editFixture{files: files}
	const direct = `import reader as lib;let p=lib.P{x:42};p.read()`
	f.compare(t, base, direct, 0)
	f.compare(t, base, direct, 1)
	f.compare(t, base, `import reader as lib;fn get<T:lib.Reader>(x:T)->i64{x.read()};get(lib.P{x:42})`, 0)
	f.compare(t, base, direct, 0)
}
