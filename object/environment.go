package object

import (
	"maps"
	"monkey-go/ast"
)

type Environment struct {
	store        map[ast.Symbol]Object
	builtins     map[string]*Builtin
	outer        *Environment
	macroContext *ast.SyntaxContext
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	env.builtins = outer.builtins
	return env
}

func NewEnvironment() *Environment {
	s := make(map[ast.Symbol]Object)
	return &Environment{store: s}
}

// NewEnvironmentWithBuiltins creates a root environment with session-local
// builtin overrides. The registry is copied and shared read-only by its children.
func NewEnvironmentWithBuiltins(builtins map[string]*Builtin) *Environment {
	env := NewEnvironment()
	env.builtins = maps.Clone(builtins)
	return env
}

// LookupBuiltin does not consult or modify ordinary variable bindings.
func (e *Environment) LookupBuiltin(name string) (*Builtin, bool) {
	builtin, ok := e.builtins[name]
	return builtin, ok
}

// NewMacroEnvironment isolates a template's own bindings for this execution.
// Declarations originating in argument syntax pass through to the caller.
func NewMacroEnvironment(outer *Environment, context *ast.SyntaxContext) *Environment {
	env := NewEnclosedEnvironment(outer)
	env.macroContext = context
	return env
}

func (e *Environment) Get(name string) (Object, bool) {
	return e.GetSymbol(ast.Symbol{Name: name})
}

func (e *Environment) Set(name string, val Object) Object {
	return e.SetSymbol(ast.Symbol{Name: name}, val)
}

func (e *Environment) Reassign(name string, val Object) (Object, bool) {
	return e.ReassignSymbol(ast.Symbol{Name: name}, val)
}

// Binding identifies an existing storage slot, even if later declarations
// shadow its name. It is obtained from ResolveBinding, not constructed directly.
type Binding struct {
	owner  *Environment
	symbol ast.Symbol
}

func (b Binding) Value() Object {
	return b.owner.store[b.symbol]
}

func (b Binding) Set(value Object) Object {
	b.owner.store[b.symbol] = value
	return value
}

// ResolveBinding resolves a symbol once for operations that read and update
// the same slot. The returned Binding is valid only if ok is true.
func (e *Environment) ResolveBinding(symbol ast.Symbol) (binding Binding, ok bool) {
	owner, key := e.resolve(symbol)
	return Binding{owner: owner, symbol: key}, owner != nil
}

func (e *Environment) GetSymbol(symbol ast.Symbol) (Object, bool) {
	owner, key := e.resolve(symbol)
	if owner == nil {
		return nil, false
	}
	return owner.store[key], true
}

func (e *Environment) SetSymbol(symbol ast.Symbol, val Object) Object {
	owner := e
	for owner.outer != nil {
		if owner.macroContext == nil || symbol.Context == owner.macroContext {
			break
		}
		owner = owner.outer
	}
	owner.store[symbol] = val
	return val
}

func (e *Environment) ReassignSymbol(symbol ast.Symbol, val Object) (Object, bool) {
	owner, key := e.resolve(symbol)
	if owner == nil {
		return nil, false
	}
	owner.store[key] = val
	return val, true
}

// A template reference first sees bindings from the same syntax origin. If
// none was executed, its free name resolves in the top-level definition scope,
// never in a caller's unrelated local scope. Macros are top-level declarations.
func (e *Environment) resolve(symbol ast.Symbol) (*Environment, ast.Symbol) {
	if owner := e.findBinding(symbol); owner != nil {
		return owner, symbol
	}
	if symbol.Context == nil {
		return nil, symbol
	}
	global := ast.Symbol{Name: symbol.Name}
	return e.root().findBinding(global), global
}

func (e *Environment) findBinding(symbol ast.Symbol) *Environment {
	for env := e; env != nil; env = env.outer {
		if _, ok := env.store[symbol]; ok {
			return env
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
