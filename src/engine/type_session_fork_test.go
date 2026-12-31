package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/typecheck"
	"testing"
)

func TestTypeSessionForkAndReconcile(t *testing.T) {
	s := NewTypeSession()
	first := analyzeForkFixture(t, s, "let x=42")
	staged := s.Fork()
	analyzeForkFixture(t, staged, "let y=1")
	if got := s.Analyze("a.mk", "y"); len(got.Diagnostics) == 0 {
		t.Fatal("fork committed")
	}
	visible := forkFixtureBindings(first, "x")
	if err := staged.ReconcileExecuted(visible); err != nil {
		t.Fatal(err)
	}
	if got := staged.Analyze("b.mk", "y"); len(got.Diagnostics) == 0 {
		t.Fatal("unexecuted binding retained")
	}
	analyzeForkFixture(t, staged, "x")
	if err := staged.ReconcileExecuted(map[ast.Symbol]uint64{{Name: "missing"}: 999999}); err == nil {
		t.Fatal("unknown root binding accepted")
	}
}

func analyzeForkFixture(t *testing.T, s *TypeSession, source string) *typecheck.Result {
	t.Helper()
	result := s.Analyze("fixture.mk", source)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	return result
}

func forkFixtureBindings(result *typecheck.Result, name string) map[ast.Symbol]uint64 {
	visible := make(map[ast.Symbol]uint64)
	for id, binding := range result.Analysis.Bindings {
		if binding.Symbol.Name == name {
			visible[binding.Symbol] = uint64(id)
		}
	}
	return visible
}
