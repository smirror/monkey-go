package semantic

import (
	"maps"
	"monkey-go/src/ast"
	"strings"
)

type scope struct {
	info    Scope
	names   map[ast.Symbol]BindingID
	outer   *scope
	context *ast.SyntaxContext
}

func (s *scope) root() *scope {
	for s.outer != nil {
		s = s.outer
	}
	return s
}

// Macro syntax delegates caller-origin declarations to their lexical owner.
// Ordinary functions and loops own declarations of all syntax origins.
func (s *scope) owner(symbol ast.Symbol) *scope {
	for s.outer != nil && s.context != nil && s.context != symbol.Context {
		s = s.outer
	}
	return s
}

func (s *scope) find(symbol ast.Symbol) (BindingID, bool) {
	for current := s; current != nil; current = current.outer {
		if id, ok := current.names[symbol]; ok {
			return id, true
		}
	}
	return 0, false
}

func (s *scope) resolve(symbol ast.Symbol) (BindingID, bool) {
	if id, ok := s.find(symbol); ok {
		return id, true
	}
	if symbol.Context != nil {
		return s.root().find(ast.Symbol{Name: symbol.Name})
	}
	return 0, false
}

// Snapshot lexical names without recording reads, captures or builtin fallbacks.
func (r *resolver) holeScope(ctx context) map[string]BindingID {
	visible := make(map[string]BindingID)
	for s := ctx.scope; s != nil; s = s.outer {
		for symbol, id := range s.names {
			if symbol.Context != nil || strings.HasPrefix(symbol.Name, "$") {
				continue // macro-private or generated binding
			}
			if _, nearer := visible[symbol.Name]; !nearer {
				visible[symbol.Name] = id
			}
		}
	}
	// Even a path-dependent name hides an outer declaration.
	maps.DeleteFunc(visible, func(_ string, id BindingID) bool {
		return id == 0 || (ctx.contract && r.result.Bindings[id].Kind != ParameterBinding)
	})
	return visible
}

func (s *scope) fork() *scope {
	if s == nil {
		return nil
	}
	copyScope := *s
	copyScope.names = maps.Clone(s.names)
	copyScope.outer = s.outer.fork()
	return &copyScope
}

// Merge does not choose one runtime branch. ID zero records a name whose
// identity or existence depends on control flow. A later let replaces it.
func mergeScopes(dst, left, right *scope) {
	for dst != nil {
		mergeNames(dst.names, left.names, right.names)
		dst, left, right = dst.outer, left.outer, right.outer
	}
}

func mergeNames(dst, left, right map[ast.Symbol]BindingID) {
	for name, id := range left {
		other, ok := right[name]
		dst[name] = commonBinding(id, other, ok)
	}
	for name := range right {
		if _, ok := left[name]; !ok {
			dst[name] = 0
		}
	}
}

func commonBinding(id, other BindingID, present bool) BindingID {
	if present && id == other {
		return id
	}
	return 0
}

func sameNames(left, right *scope) bool {
	for left != nil {
		if !maps.Equal(left.names, right.names) {
			return false
		}
		left, right = left.outer, right.outer
	}
	return true
}

func replaceNames(dst, src *scope) {
	for dst != nil {
		dst.names = src.names
		dst, src = dst.outer, src.outer
	}
}
