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

func checkEdit(t *testing.T, cache *compiler.EditCache, checked *typecheck.Result, sources []compiler.ModuleSource, hits int) *bytecode.Program {
	t.Helper()
	p, n, reports := cache.Compile(checked, sources)
	if len(reports) != 0 || n != hits {
		t.Fatalf("hits=%d want %d, diagnostics=%v", n, hits, reports)
	}
	fresh, errors := new(compiler.Session).CompileWithModules(checked, sources)
	if len(errors) != 0 || !reflect.DeepEqual(p, fresh) {
		t.Fatalf("cached program differs from fresh compilation: %v", errors)
	}
	return p
}

func (files checkedSources) compare(t *testing.T, cache *compiler.EditCache, base *engine.TypeSession, source string, hits int) *bytecode.Program {
	t.Helper()
	checked, units := editAnalysis(t, base, source)
	p := checkEdit(t, cache, checked, units, hits)
	got := vm.Run(p)
	want := engine.NewSession(engine.Options{Typed: true, Modules: engine.ModuleOptions{Source: files}}).Execute("entry.mk", source)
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
	var cache compiler.EditCache
	first := files.compare(t, &cache, old, `import outer as m;"old entry";m.x+1`, 0)
	size := int(first.Modules[1].End) * bytecode.InstructionWidth
	if cache.RetainedBytes() != size {
		t.Fatal(cache.RetainedBytes(), size)
	}
	files.compare(t, &cache, old, "\nimport outer as m;m.x+3", 2)
	files["outer.mk"] = `import base as b;fn get()->i64{b.add(2)};{"get":get}`
	files.compare(t, &cache, base, `import outer as m;m.get()`, 1)
	files.compare(t, &cache, base, `import base as m;m.add(7)`, 1)
	if got := vm.Run(first); len(got.Diagnostics) != 0 || got.Value.Inspect() != "42" {
		t.Fatal(got)
	}
	cache.Reset()
	if cache.RetainedBytes() != 0 {
		t.Fatal("retained code after reset")
	}
	files.compare(t, &cache, base, `import base as m;m.add(2)`, 0)
}

func TestEditCacheIdentity(t *testing.T) {
	files := checkedSources{"m.mk": `{"n":42}`}
	const source = `import m as m;m.n`
	checked, units := editAnalysis(t, files.session(), source)
	otherChecked, other := editAnalysis(t, files.session(), source)
	var cache compiler.EditCache
	checkEdit(t, &cache, checked, units, 0)
	changed := []compiler.ModuleSource{{Layout: units[0].Layout, Checked: other[0].Checked}}
	checkEdit(t, &cache, checked, changed, 0)
	checkEdit(t, &cache, otherChecked, other, 0)
}

func TestEditCacheFailedBuild(t *testing.T) {
	files := checkedSources{"m.mk": `{"n":42}`}
	checked, units := editAnalysis(t, files.session(), `import m as m;m.n`)
	var cache compiler.EditCache
	checkEdit(t, &cache, checked, units, 0)
	before := cache
	bad := engine.AnalyzeTypes("entry.mk", "["+strings.Repeat("1,", bytecode.MaxStack)+"1;]")
	if bad.Next == nil || len(bad.Diagnostics) != 0 {
		t.Fatal(bad.Diagnostics)
	}
	if p, n, d := cache.Compile(bad, units); p != nil || n != 1 || len(d) == 0 {
		t.Fatal(n, d)
	}
	rejectMissingSnapshots(t, &cache, checked)
	if cache != before {
		t.Fatal("failure replaced checkpoint")
	}
	checkEdit(t, &cache, checked, units, 1)
	checkEdit(t, &cache, engine.AnalyzeTypes("entry.mk", "42"), nil, 0)
	if cache.RetainedBytes() != 0 {
		t.Fatal("retained removed modules")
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
	var cache compiler.EditCache
	files.compare(t, &cache, base, `import poly as m;m.id(m.n)`, 0)
	files.compare(t, &cache, base, `import poly as m;m.id(true)`, 1)
}

func TestEditCacheEntryWitnesses(t *testing.T) {
	files := checkedSources{"reader.mk": `interface Reader{read(self)->i64};struct P{x:i64};impl P:Reader{read(self){self.x}};{"P":P,"Reader":Reader}`}
	base := files.session()
	pinEditModule(t, base, "reader.mk")
	var cache compiler.EditCache
	const direct = `import reader as lib;let p=lib.P{x:42};p.read()`
	files.compare(t, &cache, base, direct, 0)
	files.compare(t, &cache, base, direct, 1)
	files.compare(t, &cache, base, `import reader as lib;fn get<T:lib.Reader>(x:T)->i64{x.read()};get(lib.P{x:42})`, 0)
	files.compare(t, &cache, base, direct, 0)
}
