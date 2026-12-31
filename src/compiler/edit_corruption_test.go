package compiler

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
	"monkey-go/src/internal/editfixture"
	"monkey-go/src/vm"
	"testing"
)

func corruptionVMValue(t *testing.T, p *bytecode.Program) string {
	t.Helper()
	r := vm.Run(p)
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	return r.Value.Inspect()
}

func TestEditCorruptPrefixConstant(t *testing.T) {
	files := editfixture.Sources{"m.mk": `{"n":40}`}
	base := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: files})
	if r := base.AnalyzeModule("m.mk"); r.Next == nil || len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	units := base.CheckedModules()
	var cache EditCache
	check := func(source string, hits int) {
		t.Helper()
		root := base.Fork().Analyze("entry.mk", source)
		fresh, reports := new(Session).CompileWithModules(root, units)
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		p, n, reports := cache.Compile(root, units)
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		got, want := corruptionVMValue(t, p), corruptionVMValue(t, fresh)
		if got != want || n != hits {
			t.Fatalf("got %s hits=%d, want %s hits=%d", got, n, want, hits)
		}
	}
	check(`import m as m;m.n+1`, 0)
	cache.saved.program.Constants[0].Integer = 99
	check(`import m as m;m.n+2`, 0)
	check(`import m as m;m.n+3`, 1)
}
