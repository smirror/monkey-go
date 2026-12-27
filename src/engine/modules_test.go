package engine

import (
	"bytes"
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/fileio"
	"strings"
	"testing"
)

type memoryModules map[string]string

func (m memoryModules) ReadText(name string) (string, fileio.Failure) {
	if text, ok := m[name]; ok {
		return text, ""
	}
	return "", fileio.NotFound
}

func moduleSession(files memoryModules) *Session {
	return NewSession(Options{Modules: ModuleOptions{Source: files}})
}

func TestModuleNamespaceAndClosure(t *testing.T) {
	s := moduleSession(memoryModules{
		"lib.mk": "let hidden = 40; let add = fn(x) { hidden + x }; {\"add\": add}",
	})
	assertValue(t, s.Execute("main.mk", "let hidden = 100; let lib = import(\"lib.mk\"); lib[\"add\"](2)"), "42")
	assertValue(t, s.Execute("next.mk", "hidden"), "100")
	assertValue(t, s.Execute("next.mk", "lib[\"hidden\"]"), "None")
	checkDiagnostic(t, s.Execute("next.mk", "add"), diagnostic.Runtime, "identifier not found: add")
}

func TestUncheckedExportDeclarations(t *testing.T) {
	s := moduleSession(memoryModules{
		"lib.mk": `let private=40;export fn add(x){private+x};export let plus=add`,
	})
	assertValue(t, s.Execute("main.mk", `let m=import("lib.mk");m["plus"](2)`), "42")
	assertValue(t, s.Execute("next.mk", `m["private"]`), "None")
}

func TestDeclaredExportsCannotBeBypassedByReturn(t *testing.T) {
	s := moduleSession(memoryModules{
		"lib.mk": `let secret=1; return {"secret":secret}; export const answer=42`,
	})
	checkDiagnostic(t, s.Execute("main.mk", `import("lib.mk")`), diagnostic.Runtime, "module cannot return before its declared exports")
}

func TestModulesUseDefinitionRelativePaths(t *testing.T) {
	s := NewSession(Options{Modules: ModuleOptions{
		Entry: "app/main.mk", Source: memoryModules{
			"app/lib/math.mk": "let call = fn() { let m = import(\"../../shared.mk\"); m[\"n\"] }; {\"call\": call}",
			"shared.mk":       "{\"n\": 42}",
		},
	}})
	assertValue(t, s.Execute("arbitrary-diagnostic-name", "let f = import(\"lib/math.mk\")[\"call\"]; f()"), "42")
	assertValue(t, s.Execute("later.mk", "f()"), "42")
}

func TestModuleCacheAndInitializationOrder(t *testing.T) {
	var out bytes.Buffer
	files := memoryModules{
		"base.mk":  "print(\"base\"); let mut n = 0; let next = fn() { n += 1 }; {\"next\": next}",
		"left.mk":  "let base = import(\"base.mk\"); print(\"left\"); {\"base\": base}",
		"right.mk": "let base = import(\"./base.mk\"); print(\"right\"); {\"base\": base}",
	}
	s := NewSession(Options{Stdout: &out, Modules: ModuleOptions{Source: files}})
	assertValue(t, s.Execute("main.mk", "let a = import(\"left.mk\"); let b = import(\"right.mk\"); a[\"base\"] == b[\"base\"]"), "true")
	assertValue(t, s.Execute("next.mk", "a[\"base\", \"next\"]() + b[\"base\", \"next\"]()"), "3")
	assertValue(t, s.Execute("next.mk", "import(\"base.mk\") == a[\"base\"]"), "true")
	if out.String() != "base\nleft\nright\n" {
		t.Fatalf("initialization output = %q", out.String())
	}
}

func TestModuleCachesAreSessionLocal(t *testing.T) {
	files := memoryModules{"lib.mk": "let mut n = 0; {\"next\": fn() { n += 1 }}"}
	a, b := moduleSession(files), moduleSession(files)
	for _, tc := range []struct {
		s    *Session
		want string
	}{{a, "1"}, {a, "2"}, {b, "1"}} {
		assertValue(t, tc.s.Execute("main.mk", "import(\"lib.mk\")[\"next\"]()"), tc.want)
	}
}

func TestModuleMacrosArePrivate(t *testing.T) {
	s := moduleSession(memoryModules{
		"lib.mk": "let twice = macro(x) { x + x }; {\"double\": fn(x) { twice(x) }}",
	})
	assertValue(t, s.Execute("main.mk", "let twice = macro(x) { x + 1 }; import(\"lib.mk\")[\"double\"](21) + twice(1)"), "44")
}

func TestModuleFailures(t *testing.T) {
	files := memoryModules{
		"a.mk":     "import(\"b.mk\")",
		"b.mk":     "import(\"./a.mk\")",
		"wrong.mk": "42",
		"key.mk":   "{1: 42}",
		"empty.mk": "// no exports",
		"bad.mk":   "\xff",
		"large.mk": strings.Repeat(" ", fileio.MaxTextBytes+1),
	}
	s := moduleSession(files)
	for _, tc := range []struct{ name, want string }{
		{"missing.mk", "cannot import missing.mk: not_found"},
		{"../outside.mk", "invalid module path"},
		{"a.mk", "cyclic module import: a.mk"},
		{"wrong.mk", "module must return a HashMap of exports"},
		{"key.mk", "module export names must be strings"},
		{"empty.mk", "module must return a HashMap of exports"},
		{"bad.mk", "module source must be UTF-8"},
		{"large.mk", "module source exceeds size limit"},
	} {
		checkDiagnostic(t, s.Execute("main.mk", "import("+fmt.Sprintf("%q", tc.name)+")"), diagnostic.Runtime, tc.want)
	}
	assertValue(t, s.Execute("main.mk", "42"), "42")
}

func TestModuleEntryCannotImportItself(t *testing.T) {
	s := NewSession(Options{Modules: ModuleOptions{Source: memoryModules{}, Entry: "main.mk"}})
	checkDiagnostic(t, s.Execute("main.mk", "import(\"main.mk\")"), diagnostic.Runtime, "cyclic module import: main.mk")
}

func TestModuleDepthLimit(t *testing.T) {
	files := memoryModules{}
	for i := range maxModuleDepth {
		name := fmt.Sprintf("m%d.mk", i)
		files[name] = fmt.Sprintf("import(\"m%d.mk\")", i+1)
	}
	checkDiagnostic(t, moduleSession(files).Execute("main.mk", "import(\"m0.mk\")"), diagnostic.Runtime, "module import depth exceeds")
}

func TestFailedModuleCanBeRetried(t *testing.T) {
	files := memoryModules{"lib.mk": "1 / 0"}
	s := moduleSession(files)
	checkDiagnostic(t, s.Execute("main.mk", "import(\"lib.mk\")"), diagnostic.Runtime, "division by zero")
	files["lib.mk"] = "{\"value\": 42}"
	assertValue(t, s.Execute("main.mk", "import(\"lib.mk\")[\"value\"]"), "42")
	files["lib.mk"] = "{\"value\": 0}"
	assertValue(t, s.Execute("main.mk", "import(\"lib.mk\")[\"value\"]"), "42")
}

func TestModuleDiagnosticsPreserveSource(t *testing.T) {
	s := moduleSession(memoryModules{
		"lib.mk": "let f = fn() { 1 / 0 }; f()",
	})
	d := checkDiagnostic(t, s.Execute("main.mk", "import(\"lib.mk\")"), diagnostic.Runtime, "division by zero")
	if d.Span.Source.Name != "lib.mk" {
		t.Fatalf("incorrect error source: %+v", d.Span)
	}
	if len(d.Stack) != 2 {
		t.Fatalf("incorrect import trace: %+v", d.Stack)
	}
	if d.Stack[1].Name != "import" || d.Stack[1].Span.Source.Name != "main.mk" {
		t.Fatalf("incorrect import frame: %+v", d.Stack[1])
	}
}

func TestModuleParseAndMacroDiagnostics(t *testing.T) {
	s := moduleSession(memoryModules{
		"syntax.mk": "let = 1",
		"macro.mk":  "let m = macro(x) { x }; m()",
	})
	for _, tc := range []struct {
		name    string
		kind    diagnostic.Kind
		message string
	}{
		{"syntax.mk", diagnostic.Syntax, "expected next token"},
		{"macro.mk", diagnostic.Macro, "expects 1 arguments"},
	} {
		d := checkDiagnostic(t, s.Execute("main.mk", "import("+fmt.Sprintf("%q", tc.name)+")"), tc.kind, tc.message)
		if d.Span.Source.Name != tc.name {
			t.Fatalf("wrong diagnostic source: %+v", d.Span)
		}
	}
}

func TestModuleDefaultDeniedAndCheck(t *testing.T) {
	checkDiagnostic(t, NewSession(Options{}).Execute("main.mk", "import(\"lib.mk\")"), diagnostic.Runtime, "module loading is disabled")
	if reports := Check("main.mk", "import(\"missing.mk\")"); len(reports) != 0 {
		t.Fatalf("check unexpectedly loaded module: %+v", reports)
	}
}

func TestModuleSharesExplicitCapabilities(t *testing.T) {
	args := []string{"original"}
	s := NewSession(Options{Args: args, Modules: ModuleOptions{Source: memoryModules{
		"lib.mk": "{\"arg\": args()[0], \"data\": read_file(\"lib.mk\")}",
	}}})
	args[0] = "changed"
	assertValue(t, s.Execute("main.mk", "import(\"lib.mk\")[\"arg\"]"), "original")
	assertValue(t, s.Execute("main.mk", "import(\"lib.mk\")[\"data\"]"), "Err(permission_denied)")
}

func TestModuleCanExportUnit(t *testing.T) {
	s := moduleSession(memoryModules{"unit.mk": "{\"value\": fn() {}()}"})
	assertValue(t, s.Execute("main.mk", "import(\"unit.mk\")[\"value\"]"), "()")
}
