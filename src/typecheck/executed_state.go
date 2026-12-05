package typecheck

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
)

// WithExecutedBindings uses the tentative successful check's type table
// with actual runtime declaration identities. It handles partial execution
// and branch-dependent declarations without checking or evaluating twice.
func (s *State) WithExecutedBindings(visible map[ast.Symbol]uint64) (*State, error) {
	names, err := s.names.WithExecutedBindings(visible)
	if err != nil {
		return nil, err
	}
	for symbol, id := range visible {
		if typ := s.bindings[semantic.BindingID(id)]; typ == nil {
			return nil, fmt.Errorf("executed binding has no checked type: %s", symbol.Name)
		}
	}
	return &State{names: names, bindings: maps.Clone(s.bindings), schemes: maps.Clone(s.schemes), declaredTypes: maps.Clone(s.declaredTypes), constants: maps.Clone(s.constants)}, nil
}
