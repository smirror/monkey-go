package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

type vmModuleSource map[string]string

func (s vmModuleSource) ReadText(path string) (string, fileio.Failure) {
	if source, ok := s[path]; ok {
		return source, ""
	}
	return "", fileio.NotFound
}

func compileVMModuleFixture(t *testing.T, source string, modules vmModuleSource) *bytecode.Program {
	t.Helper()
	analysis := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: modules})
	checked := analysis.Analyze("entry.mk", source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	var c compiler.Session
	program, reports := c.CompileWithModules(checked, analysis.CheckedModules())
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	return program
}

func TestModuleMachineCachesNamespace(t *testing.T) {
	program := compileVMModuleFixture(t, `import lib as lib;import lib as other;lib.add(20)+other.add(2)`,
		vmModuleSource{"lib.mk": `fn add(x:i64)->i64{x+10};{"add":add}`})
	runtime := NewSession(Options{})
	result, ok := runtime.Append(program)
	if !ok || len(result.Diagnostics) != 0 {
		t.Fatal(result)
	}
	if result.Value.Inspect() != "42" {
		t.Fatal(result.Value)
	}
	if len(runtime.InitializedModules()) != 1 {
		t.Fatal("missing initialized namespace")
	}
	if len(runtime.machine.moduleCache) != 1 {
		t.Fatal("module initialized twice")
	}
}

func TestModuleCallTrace(t *testing.T) {
	program := compileVMModuleFixture(t, `import lib as lib;lib.x`,
		vmModuleSource{"lib.mk": `fn divide(n:i64)->i64{1/n};let x=divide(0);{"x":x}`})
	check := func(want string) {
		t.Helper()
		result := Run(program)
		if len(result.Diagnostics) != 1 {
			t.Fatal(result)
		}
		stack := result.Diagnostics[0].Stack
		if len(stack) != 2 || stack[0].Name != want || stack[1].Name != "import" ||
			stack[0].Span.Source.Name != "lib.mk" || stack[1].Span.Source.Name != "entry.mk" {
			t.Fatalf("unexpected module trace: %+v", stack)
		}
	}
	check("divide")
	program.CallNames = nil // Optional metadata; import sites still have a name.
	check("<anonymous>")
}

func TestFailedModuleMachineClearsSlots(t *testing.T) {
	program := compileVMModuleFixture(t, `import lib as lib;lib.x`,
		vmModuleSource{"lib.mk": `let x=42;1/0;{"x":x}`})
	runtime := NewSession(Options{})
	result, ok := runtime.Append(program)
	if !ok || len(result.Diagnostics) != 1 {
		t.Fatal(result)
	}
	plan := program.Modules[0]
	for slot := plan.FirstSlot; slot < plan.EndSlot; slot++ {
		if runtime.InitializedRootSlot(slot) {
			t.Fatal("failed initializer left a root cell")
		}
	}
	if len(runtime.InitializedModules()) != 0 {
		t.Fatal("failed namespace cached")
	}
}

func TestModuleRuntimeInvalidBoundaries(t *testing.T) {
	layout, err := types.NewModuleNamespace("empty.mk", nil)
	if err != nil {
		t.Fatal(err)
	}
	m := machine{program: &bytecode.Program{Modules: []bytecode.ModulePlan{{Layout: layout}}}, loadingModules: map[uint32]bool{0: true}}
	if m.importModule(0) == nil {
		t.Fatal("cyclic initialization accepted")
	}
	if m.finishModule(0) == nil {
		t.Fatal("unmatched module finish accepted")
	}
	if m.loadRootValue(0) == nil {
		t.Fatal("invalid root read accepted")
	}
	if _, err := moduleNamespace(layout, &object.Integer{}); err == nil {
		t.Fatal("invalid exports accepted")
	}
}
