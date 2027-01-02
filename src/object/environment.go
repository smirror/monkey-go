package object

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// RuntimeTrace observes argument reads, host selectors and cleanup sites. Failing
// indicates a primary error is already unwinding before this cleanup starts.
type RuntimeTrace struct {
	Args         func()
	HostSelector func(string)
	Cleanup      func(site token.Span, failing bool)
}

type Environment struct {
	Cleanup func(site token.Span, failing bool)
	// Most loop and call scopes fit here. Captures copy slots but share cells.
	local [2]*localBinding
	store map[ast.Symbol]*bindingCell

	builtins     map[string]*Builtin
	outer        *Environment
	macroContext *ast.SyntaxContext
	arrayStorage ArrayStorageMode
	shared       bool
	InDeferBody  bool                   // inherited by blocks, reset at function boundaries
	methods      *nominalMethodRegistry // shared session registry for checked nominal calls
}

type localBinding struct {
	symbol ast.Symbol
	cell   bindingCell
}

type bindingCell struct {
	value      Object
	mutable    bool
	reusable   bool
	resolvedID uint64
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	return &Environment{
		Cleanup: outer.Cleanup, outer: outer, builtins: outer.builtins,
		methods: outer.methods, arrayStorage: outer.arrayStorage, InDeferBody: outer.InDeferBody,
	}
}

// IterationScope owns one loop frame. Only captures and resolved bindings
// may outlive Next. Both pin their cells before exposing them.
type IterationScope struct{ env *Environment }

func (s *IterationScope) Next(outer *Environment, variable *ast.Identifier, value Object) *Environment {
	if s.env == nil {
		s.env = new(Environment)
	}
	slot := s.env.local[0]
	*s.env = *NewEnclosedEnvironment(outer)
	if variable != nil {
		if slot == nil || !slot.cell.reusable {
			slot = new(localBinding)
		}
		slot.symbol = variable.Symbol()
		slot.cell = bindingCell{value: value, mutable: variable.Mutable, reusable: true}
		s.env.local[0] = slot
	}
	return s.env
}

func NewEnvironment() *Environment {
	return &Environment{methods: newNominalMethodRegistry()}
}

// NewEnvironmentWithBuiltins creates a root environment with session-local
// builtin overrides. The registry is copied and shared read-only by its children.
func NewEnvironmentWithBuiltins(builtins map[string]*Builtin) *Environment {
	env := NewEnvironment()
	env.builtins = maps.Clone(builtins)
	return env
}

// Capture snapshots visible names, not their values. Each existing binding
// cell remains shared; new declarations cannot redirect a captured name.
// Copy-on-write maps defer copying until a declaration actually changes a
// shared scope. A session serializes access to its environments.
func (e *Environment) Capture() *Environment {
	if e == nil {
		return nil
	}
	e.shared = true
	if slot := e.local[0]; slot != nil && slot.cell.reusable {
		slot.cell.reusable = false
	}
	snapshot := *e
	snapshot.outer = e.outer.Capture()
	return &snapshot
}

func (e *Environment) LookupBuiltin(name string) (*Builtin, bool) {
	builtin, ok := e.builtins[name]
	return builtin, ok
}

// NewMacroEnvironment isolates template-introduced bindings. Declarations
// originating in argument syntax pass through to the caller.
func NewMacroEnvironment(outer *Environment, context *ast.SyntaxContext) *Environment {
	env := NewEnclosedEnvironment(outer)
	env.macroContext = context
	return env
}

func (e *Environment) Get(name string) (Object, bool) {
	return e.GetSymbol(ast.Symbol{Name: name})
}

// Set declares a new mutable host binding. It never changes an existing
// cell, even if the previous declaration was immutable.
func (e *Environment) Set(name string, val Object) Object {
	return e.SetSymbol(ast.Symbol{Name: name}, val)
}

func (e *Environment) Reassign(name string, val Object) (Object, bool) {
	return e.ReassignSymbol(ast.Symbol{Name: name}, val)
}

// Binding identifies a stable storage cell, independent of later shadowing.
type Binding struct {
	cell *bindingCell
}

func (b Binding) Value() Object {
	return b.cell.value
}

func (b Binding) Mutable() bool {
	return b.cell != nil && b.cell.mutable
}

// Set rejects immutable or unresolved bindings. Only a fresh declaration
// creates a new cell; direct host callers cannot bypass mutability.
func (b Binding) Set(value Object) Object {
	if !b.Mutable() {
		return nil
	}
	b.cell.value = value
	return value
}

func (e *Environment) ResolveBinding(symbol ast.Symbol) (Binding, bool) {
	cell := e.resolve(symbol)
	if cell != nil && cell.reusable {
		cell.reusable = false
	}
	return Binding{cell: cell}, cell != nil
}

func (e *Environment) GetSymbol(symbol ast.Symbol) (Object, bool) {
	cell := e.resolve(symbol)
	if cell == nil {
		return nil, false
	}
	return cell.value, true
}

func (e *Environment) SetSymbol(symbol ast.Symbol, val Object) Object {
	return e.DeclareSymbol(symbol, val, true)
}

// DeclareSymbol introduces a distinct cell in the appropriate lexical scope.
// Macro argument declarations retain caller scope, while introduced names
// belong to their expansion. No existing cell is overwritten.
func (e *Environment) DeclareSymbol(symbol ast.Symbol, val Object, mutable bool) Object {
	return e.DeclareResolvedSymbol(symbol, val, mutable, 0)
}

// DeclareResolvedSymbol retains the static declaration identity in the
// actual cell. Dynamic execution and host-created bindings use zero.
func (e *Environment) DeclareResolvedSymbol(symbol ast.Symbol, val Object, mutable bool, id uint64) Object {
	owner := e.declarationOwner(symbol)
	cell := bindingCell{value: val, mutable: mutable, resolvedID: id}
	if owner.outer != nil {
		for i, slot := range owner.local {
			if slot == nil || slot.symbol == symbol {
				owner.local[i] = &localBinding{symbol, cell}
				return val
			}
		}
	}
	if owner.store == nil {
		owner.store = make(map[ast.Symbol]*bindingCell)
	} else if owner.shared {
		owner.store = maps.Clone(owner.store)
	}
	owner.shared = false
	owner.store[symbol] = new(cell)
	return val
}

func (e *Environment) declarationOwner(symbol ast.Symbol) *Environment {
	for e.outer != nil {
		if e.macroContext == nil || symbol.Context == e.macroContext {
			break
		}
		e = e.outer
	}
	return e
}

func (e *Environment) ReassignSymbol(symbol ast.Symbol, val Object) (Object, bool) {
	binding, ok := e.ResolveBinding(symbol)
	if !ok || !binding.Mutable() {
		return nil, false
	}
	return binding.Set(val), true
}

// Template references first see bindings of the same syntax origin, then
// resolve free names at the top level, never in an unrelated caller scope.
func (e *Environment) resolve(symbol ast.Symbol) *bindingCell {
	if cell := e.findBinding(symbol); cell != nil {
		return cell
	}
	if symbol.Context == nil {
		return nil
	}
	return e.root().findBinding(ast.Symbol{Name: symbol.Name})
}

func (e *Environment) findBinding(symbol ast.Symbol) *bindingCell {
	for env := e; env != nil; env = env.outer {
		for _, slot := range env.local {
			if slot != nil && slot.symbol == symbol {
				return &slot.cell
			}
		}
		if cell := env.store[symbol]; cell != nil {
			return cell
		}
	}
	return nil
}

func (e *Environment) root() *Environment {
	for e.outer != nil {
		e = e.outer
	}
	return e
}

// ExecutedRootBindings snapshots the visible root cells after execution,
// including when evaluation stopped with a diagnostic. Captured shadowed
// cells remain intact, but cannot redirect the current visible names.
func (e *Environment) ExecutedRootBindings() map[ast.Symbol]uint64 {
	root := e.root()
	result := make(map[ast.Symbol]uint64, len(root.store))
	for symbol, cell := range root.store {
		result[symbol] = cell.resolvedID
	}
	return result
}

// SetExperimentalArrayStorage configures a root before executing code.
// Existing child environments and array values retain their original policy.
func (e *Environment) SetExperimentalArrayStorage(mode ArrayStorageMode) { e.arrayStorage = mode }

// NewArray adopts freshly evaluated elements in compatibility mode. The
// experimental modes snapshot primitive values or immutable element slots.
func (e *Environment) NewArray(elements []Object) *Array {
	return newArrayWithStorage(elements, e.arrayStorage)
}
