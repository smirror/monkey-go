package compiler

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
	"testing"
)

func integrityModule(t *testing.T) ModuleSource {
	t.Helper()
	layout, err := types.NewModuleNamespace("m.mk", nil)
	if err != nil {
		t.Fatal(err)
	}
	return ModuleSource{Layout: layout, Checked: testCompiler(t, `42;()`).checked}
}

func TestEditCacheIntegrity(t *testing.T) {
	units := []ModuleSource{integrityModule(t)}
	checked := testCompiler(t, "1").checked
	var cache EditCache
	check := func(want int) *bytecode.Program {
		t.Helper()
		p, n, reports := cache.Compile(checked, units)
		if n != want || len(reports) != 0 {
			t.Fatalf("hits=%d want %d, diagnostics=%v", n, want, reports)
		}
		if got := p.Constants[0].Integer; got != 42 {
			t.Fatalf("constant=%d want 42", got)
		}
		return p
	}
	p := check(0)
	p.Code[0] = 255
	p.Constants[0].Integer = 0
	p.Spans = nil
	check(1)
	for _, damage := range []func(*editCheckpoint){
		func(e *editCheckpoint) { e.program.Version++ },
		func(e *editCheckpoint) { e.program.Code[0] = 255 },
		func(e *editCheckpoint) { e.program.Code[1]++ },
		func(e *editCheckpoint) { e.program.Code = nil },
		func(e *editCheckpoint) { e.program.Constants = nil },
		func(e *editCheckpoint) { e.marks[0].unit = nil },
		func(e *editCheckpoint) { e.program.Spans[0].Start.Column++ },
		func(e *editCheckpoint) { e.marks[0].unit.slots[123] = 1 },
		func(e *editCheckpoint) { e.marks[0].tables.constants-- },
	} {
		damage(cache.saved)
		check(0)
	}
}
