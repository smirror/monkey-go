package object

import "monkey-go/src/ast"

// CaptureFunction keeps the root for macro definition scope and private
// methods. Checked local dependencies share cells, never copies of values.
func (e *Environment) CaptureFunction(names []ast.Symbol) *Environment {
	if names == nil || e.outer == nil {
		return e.Capture()
	}
	root := e.root().Capture()
	if len(names) == 0 {
		return root
	}
	local := *root
	local.outer = root
	for scope := e; scope.outer != nil; scope = scope.outer {
		if e.canShare(scope.store, names) {
			scope.shared = true
			local.store = scope.store
			return &local
		}
	}
	local.shared = false
	local.store = e.selectedBindings(names)
	return &local
}

func (e *Environment) selectedBindings(names []ast.Symbol) map[ast.Symbol]*bindingCell {
	store := make(map[ast.Symbol]*bindingCell, len(names))
	for _, name := range names {
		if b, ok := e.ResolveBinding(name); ok {
			store[name] = b.cell
		}
	}
	return store
}

// A whole scope is reusable only if no nearer declaration shadows a cell.
func (e *Environment) canShare(store map[ast.Symbol]*bindingCell, names []ast.Symbol) bool {
	if len(store) != len(names) {
		return false
	}
	for _, name := range names {
		if cell := store[name]; cell == nil || cell != e.findBinding(name) {
			return false
		}
	}
	return true
}
