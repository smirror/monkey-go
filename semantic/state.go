package semantic

import (
	"maps"
	"monkey-go/ast"
	"monkey-go/types"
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
}

// State is a persistent, immutable lexical snapshot of accepted submissions.
// It is separate from runtime state; an engine must choose when to commit
// Next (including reconciliation after partial runtime failure).
type State struct {
	names      map[ast.Symbol]BindingID
	builtins   map[string]BindingID
	bindings   map[BindingID]Binding
	signatures map[BindingID]signature
	bindingTypes map[BindingID]*types.Type
	bindingSchemes map[BindingID]types.Scheme
	ids        counters
	rootSlots  int
}

func NewState(options Options) *State {
	s := &State{
		names:      make(map[ast.Symbol]BindingID),
		builtins:   make(map[string]BindingID),
		bindings:   make(map[BindingID]Binding),
		signatures: make(map[BindingID]signature),
		bindingTypes: make(map[BindingID]*types.Type),
		bindingSchemes: make(map[BindingID]types.Scheme),
		ids:        counters{frame: rootFrameID, scope: rootScopeID},
	}
	names := slices.Clone(options.Builtins)
	slices.Sort(names)
	for _, name := range slices.Compact(names) {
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
	out.bindings = maps.Clone(s.bindings)
	out.builtins = maps.Clone(s.builtins)
	out.signatures = maps.Clone(s.signatures)
	out.bindingSchemes = maps.Clone(s.bindingSchemes)
	if out.bindingSchemes == nil {
		out.bindingSchemes = make(map[BindingID]types.Scheme)
	}
	out.bindingTypes = maps.Clone(s.bindingTypes)
	if out.bindingTypes == nil {
		out.bindingTypes = make(map[BindingID]*types.Type)
	}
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

// LookupType returns the checked type of a visible global, if known.
func (s *State) LookupType(name string) (*types.Type, bool) {
	binding, ok := s.Lookup(name)
	if !ok {
		return nil, false
	}
	typ, ok := s.bindingTypes[binding.ID]
	return typ, ok
}

// LookupScheme returns a generalized immutable function binding, if known.
func (s *State) LookupScheme(name string) (types.Scheme, bool) {
	binding, ok := s.Lookup(name)
	if !ok {
		return types.Scheme{}, false
	}
	scheme, ok := s.bindingSchemes[binding.ID]
	return scheme, ok
}
