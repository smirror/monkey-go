package effects_test

import (
	"monkey-go/src/effects"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/typecheck"
	"testing"
)

type sources map[string]string

func (s sources) ReadText(name string) (string, fileio.Failure) {
	if source, ok := s[name]; ok {
		return source, ""
	}
	return "", fileio.NotFound
}

func checkProject(t *testing.T, source string, files sources) (*typecheck.Result, []typecheck.ModuleSnapshot) {
	t.Helper()
	s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: files, Entry: inferenceEntry})
	root := s.Analyze(inferenceEntry, source)
	if root.Next == nil || len(root.Diagnostics) > 0 {
		t.Fatal(root.Diagnostics)
	}
	return root, s.CheckedModules()
}

func analyzeProject(t *testing.T, source string, files sources) effects.Report {
	t.Helper()
	r, ms := checkProject(t, source, files)
	out, err := effects.Analyze(inferenceEntry, r, ms)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestModuleInitializationAndAliasedExport(t *testing.T) {
	const entry = `import lib as lib; let load=lib.run; fn caller(){load()}`
	files := sources{"lib.mk": `print(1);fn run(){42};fn work(){readFile("input");42};{"run":work}`}
	r := analyzeProject(t, entry, files)
	init := r[effects.ID{Module: inferenceEntry, Name: effects.Init}]
	if len(init) != 1 || len(init[effects.Stdout]) == 0 {
		t.Fatalf("initializer executed the wrong body: %v", init)
	}
	caller := r[effects.ID{Module: inferenceEntry, Name: "caller"}]
	path := caller[effects.FileRead]
	if len(caller) != 1 || len(path) != 2 {
		t.Fatalf("caller: %v", caller)
	}
	if path[1].Owner != (effects.ID{Module: "lib.mk", Name: "work"}) || path[1].Span.Source.Name != "lib.mk" {
		t.Fatalf("wrong callee: %v", path)
	}
	files["lib.mk"] = `print(1);fn work(){42};{"run":work}`
	if after := analyzeProject(t, entry, files)[path[0].Owner]; len(after) != 0 {
		t.Fatalf("stale callee summary: %v", after)
	}
}

func TestModuleExportTuple(t *testing.T) {
	const entry = `import lib as m;fn f(){m.run()}`
	r, modules := checkProject(t, entry, sources{"lib.mk": `type Id u8;{"Id":Id,"run":fn(){print(1)}}`})
	report, err := effects.Analyze(inferenceEntry, r, modules)
	if err != nil {
		t.Fatal(err)
	}
	if len(report[effects.ID{Module: inferenceEntry, Name: "f"}][effects.Stdout]) == 0 {
		t.Fatal("type export displaced run")
	}

	_, onlyTypes := checkProject(t, `import lib as m;type Local m.Id`, sources{"lib.mk": `type Id u8;{"Id":Id}`})
	modules[0].Checked = onlyTypes[0].Checked
	if _, err := effects.Analyze(inferenceEntry, r, modules); err == nil || err.Error() != "effects: incomplete export tuple" {
		t.Fatalf("mismatched snapshot: %v", err)
	}
}

func TestCheckedStandardEffects(t *testing.T) {
	r := analyzeProject(t, `import std.fs as fs;import std.host as h;
	fn read(){fs.readBytes("data")};fn write(){fs.writeBytes("data",[1])};fn opaque(){h.callI64("x",42)}`, nil)
	for fn, want := range map[string]effects.Kind{"read": effects.FileRead, "write": effects.FileWrite, "opaque": effects.Unknown} {
		s := r[effects.ID{Module: inferenceEntry, Name: fn}]
		if len(s[want]) == 0 {
			t.Errorf("%s: got %v, want %v", fn, s, want)
		}
	}
	if s := r[effects.ID{Module: inferenceEntry, Name: effects.Init}]; len(s) > 0 {
		t.Fatalf("import alone invoked a capability: %v", s)
	}
}

func TestHostSourcesAndPermissions(t *testing.T) {
	const source = `import std.host as h; import std.time as time;
	fn opaque(){h.callI64("external",42)};fn parse(){time.parseInstant("2025-01-01T00:00:00Z")}`
	r := analyzeProject(t, source, nil)
	host := r[effects.ID{Module: inferenceEntry, Name: "opaque"}]
	parse := r[effects.ID{Module: inferenceEntry, Name: "parse"}]
	for _, k := range []effects.Kind{effects.Clock, effects.Random} {
		if len(host[k]) == 0 || len(parse[k]) != 0 {
			t.Errorf("%s: opaque %v, parsing %v", k, host, parse)
		}
	}
	// Inspecting the checked module must not expose its private operations.
	if got := engine.AnalyzeTypes(inferenceEntry, `hostCallI64("external",42)`); len(got.Diagnostics) == 0 {
		t.Fatal("private host primitive became accessible")
	}
}

func TestMissingAndRejectedInputs(t *testing.T) {
	r, modules := checkProject(t, `import lib as m;fn f(){m.run()}`, sources{"lib.mk": `{"run":fn(){print(1)}}`})
	partial, err := effects.Analyze(inferenceEntry, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{effects.Init, "f"} {
		if len(partial[effects.ID{Module: inferenceEntry, Name: name}][effects.Unknown]) == 0 {
			t.Errorf("missing dependency: %s appears pure", name)
		}
	}
	if _, err = effects.Analyze(inferenceEntry, r, append(modules, modules...)); err == nil {
		t.Fatal("accepted duplicate module")
	}
	bad := engine.AnalyzeTypes(inferenceEntry, "missing()")
	if _, err = effects.Analyze(inferenceEntry, bad, nil); err == nil {
		t.Fatal("accepted rejected source")
	}
}
