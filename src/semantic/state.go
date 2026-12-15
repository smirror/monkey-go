package semantic

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"slices"
)

const rootFrameID FrameID = 1
const rootScopeID ScopeID = 1

type External struct {
	Name    string
	Mutable bool
	Module  bool
}

type Options struct {
	Builtins  []string
	Externals []External
}

type counters struct {
	binding BindingID
	frame   FrameID
	scope   ScopeID
	loop    LoopID
}

type signature struct {
	known bool
	modes []ArgumentMode
	result *signature // immutable callable result annotation, if present
}

// State is a persistent, immutable lexical snapshot of accepted submissions.
// It is separate from runtime state; an engine must choose when to commit
// Next (including reconciliation after partial runtime failure).
type State struct {
	names      map[ast.Symbol]BindingID
	builtins   map[string]BindingID // immutable after NewState
	bindings   map[BindingID]Binding
	signatures map[BindingID]signature
	typeShapes map[string]annotationShape
	genericAliasShapes map[string]*ast.TypeAliasStatement
	interfaceMethods map[string]bool
	ids        counters
	rootSlots  int
}

func NewState(options Options) *State {
	names := slices.Clone(options.Builtins)
	slices.Sort(names)
	names = slices.Compact(names)
	s := &State{
		names:      make(map[ast.Symbol]BindingID),
		builtins:   make(map[string]BindingID, len(names)),
		bindings:   make(map[BindingID]Binding, len(names)+len(options.Externals)),
		signatures: make(map[BindingID]signature, len(names)),
		typeShapes: make(map[string]annotationShape),
		genericAliasShapes: make(map[string]*ast.TypeAliasStatement),
		interfaceMethods:make(map[string]bool),
		ids:        counters{frame: rootFrameID, scope: rootScopeID},
	}
	for _, name := range names {
		s.addBuiltin(name)
	}
	for _, external := range options.Externals {
		s.addExternal(external)
	}
	return s
}

func (s *State) addBuiltin(name string) {
	s.ids.binding++
	id := s.ids.binding
	s.builtins[name] = id
	s.bindings[id] = Binding{ID: id, Symbol: ast.Symbol{Name: name}, Kind: BuiltinBinding, Slot: -1}
	s.signatures[id] = signature{known: true}
}

func (s *State) addExternal(external External) {
	s.ids.binding++
	id := s.ids.binding
	kind := GlobalBinding
	if external.Module {
		kind = ModuleBinding
	}
	symbol := ast.Symbol{Name: external.Name}
	s.names[symbol] = id
	s.bindings[id] = Binding{
		ID: id, Symbol: symbol, Kind: kind, Frame: rootFrameID, Scope: rootScopeID,
		Slot: s.rootSlots, Mutable: external.Mutable,
	}
	s.rootSlots++
}

func (s *State) copy() *State {
	out := *s
	out.names = maps.Clone(s.names)
	out.signatures = maps.Clone(s.signatures)
	out.typeShapes = maps.Clone(s.typeShapes)
	out.genericAliasShapes = maps.Clone(s.genericAliasShapes)
	out.interfaceMethods=maps.Clone(s.interfaceMethods)
	return &out
}

// Lookup exposes a definite visible global or builtin from this snapshot.
// A path-dependent name is not a usable binding and hides builtin fallback.
func (s *State) Lookup(name string) (Binding, bool) {
	id, ok := s.names[ast.Symbol{Name: name}]
	if !ok {
		id = s.builtins[name]
	}
	binding, found := s.bindings[id]
	return binding, found
}

// WithExecutedBindings reconciles the tentative lexical snapshot with the
// root cells actually installed by checked execution. Keep all historical
// binding IDs (closures may capture a shadowed cell), but expose only the
// names installed by the runtime. Never invent a type for an unknown cell.
func (s *State) WithExecutedBindings(visible map[ast.Symbol]uint64) (*State, error) {
	// Only visibility changes. Resolve copies the snapshot before extending it.
	next := *s
	next.names = make(map[ast.Symbol]BindingID, len(visible))
	for symbol, actual := range visible {
		id := BindingID(actual)
		binding, ok := s.bindings[id]
		if !ok || !executedBindingMatches(binding, symbol) {
			return nil, fmt.Errorf("unrecognized executed binding: %s (ID %d)", symbol.Name, id)
		}
		next.names[symbol] = id
	}
	return &next, nil
}

func executedBindingMatches(binding Binding, symbol ast.Symbol) bool {
	if binding.Scope != rootScopeID {
		return false
	}
	return binding.Symbol == symbol
}
