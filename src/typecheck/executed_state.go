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
	methods := maps.Clone(s.methods)
	executed := make(map[semantic.BindingID]bool, len(visible))
	for _, id := range visible {
		executed[semantic.BindingID(id)] = true
	}
	maps.DeleteFunc(methods, func(_ methodKey, id semantic.BindingID) bool { return !executed[id] })
	associated:=maps.Clone(s.associated)
	maps.DeleteFunc(associated,func(_ methodKey,id semantic.BindingID)bool{return !executed[id]})
	impls := maps.Clone(s.impls)
	maps.DeleteFunc(impls, func(_ implKey, impl implementation) bool { return !executed[impl.marker] })
	return &State{ownedNominals:maps.Clone(s.ownedNominals),moduleImports:maps.Clone(s.moduleImports),impls: impls, names: names, bindings: maps.Clone(s.bindings), schemes: maps.Clone(s.schemes), declaredTypes: maps.Clone(s.declaredTypes), genericTypes: maps.Clone(s.genericTypes), genericAliases: maps.Clone(s.genericAliases), constants: maps.Clone(s.constants), methods: methods, associated:associated, interfaces:maps.Clone(s.interfaces)}, nil
}
