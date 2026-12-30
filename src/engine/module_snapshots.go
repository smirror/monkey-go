package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

// CheckedModuleSnapshot is the accepted, immutable analysis used by another
// backend. The source provider is not exposed to the runtime.
type CheckedModuleSnapshot = typecheck.ModuleSnapshot

// CheckedModules returns dependencies before their importers. Each
// snapshot is shared read-only with the compiler, like TypeSession.Analyze.
func (s *TypeSession) CheckedModules() []CheckedModuleSnapshot {
	if s.modules == nil {
		return nil
	}
	out := make([]CheckedModuleSnapshot, 0, len(s.modules.order))
	for _, path := range s.modules.order {
		plan := s.modules.plans[path]
		out = append(out, CheckedModuleSnapshot{Layout: plan.layout, Checked: plan.checked})
	}
	return out
}

// ReconcileExecutedModules discards ambient conformance from namespaces
// whose initializer did not finish. Checked source plans remain cached.
func (s *TypeSession) ReconcileExecutedModules(visible map[ast.Symbol]uint64, ready map[types.ID]bool) error {
	if err := s.ReconcileExecuted(visible); err != nil {
		return err
	}
	s.state = s.state.WithInitializedModules(ready)
	return nil
}
