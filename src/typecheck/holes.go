package typecheck

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// TypedHole describes a single occurrence, not a name shared between sites.
// Expected is nil when the surrounding constraints do not determine a type.
// Named rigid variables are retained rather than instantiated.
type TypedHole struct {
	Name     string
	Span     token.Span
	Expected *types.Type
	Scope    []HoleBinding
}

// HoleBinding identifies the declaration visible at a hole. Type can be nil
// during error recovery if its declaration was not checked.
type HoleBinding struct {
	Name string
	ID   semantic.BindingID
	Type *types.Type
}

func (c *checker) hole(n *ast.HoleExpression, expected *types.Type) *types.Type {
	if expected == nil {
		expected = types.FreshVariable()
	}
	if c.holes == nil {
		c.holes = make(map[*ast.HoleExpression]TypedHole)
	}
	c.holes[n] = c.snapshotHole(n, expected)
	return expected
}

// Save branch-local facts now, but wait for later constraints to resolve
// them. Looking names up again at the end would lose narrowing/shadowing.
func (c *checker) snapshotHole(n *ast.HoleExpression, expected *types.Type) TypedHole {
	h := TypedHole{Name: n.Name, Span: n.Span(), Expected: expected}
	scope := c.result.Analysis.HoleScopes[n]
	for _, name := range slices.Sorted(maps.Keys(scope)) {
		id := scope[name]
		t := c.flow[id]
		if t == nil {
			t = c.bindings[id]
		}
		h.Scope = append(h.Scope, HoleBinding{name, id, t})
	}
	return h
}

// An invalid callee, arity or annotation may prevent ordinary type checking
// from visiting a hole. Such a site must still be reported as unresolved.
func (c *checker) resolveHole(n *ast.HoleExpression) TypedHole {
	h, ok := c.holes[n]
	if !ok {
		h = c.snapshotHole(n, nil)
	}
	h.Expected = c.solver.Resolve(h.Expected)
	if h.Expected.Kind() == types.Variable && !c.solver.IsRigid(h.Expected.ID()) {
		h.Expected = nil
	}
	for i, b := range h.Scope {
		// A forward-visible function may not have been checked at the
		// hole. Resolve it by its original binding, not the current name.
		if b.Type == nil {
			b.Type = c.bindings[b.ID]
		}
		h.Scope[i].Type = c.solver.Resolve(b.Type)
	}
	return h
}

func (c *checker) reportHoles() {
	if len(c.result.Analysis.HoleScopes) == 0 {
		return
	}
	for n := range c.result.Analysis.HoleScopes {
		c.result.Holes = append(c.result.Holes, c.resolveHole(n))
	}
	// Macro expansion can reuse one source site. Collapse identical reports,
	// but retain distinct constraints if the macro uses it in different ways.
	slices.SortFunc(c.result.Holes, func(a, b TypedHole) int {
		if order := cmp.Compare(a.Span.Start.Offset, b.Span.Start.Offset); order != 0 {
			return order
		}
		return strings.Compare(a.message(), b.message())
	})
	c.result.Holes = slices.CompactFunc(c.result.Holes, func(a, b TypedHole) bool {
		return a.Span == b.Span && a.message() == b.message()
	})
	for _, h := range c.result.Holes {
		c.errorAt(h.Span, "%s", h.message())
	}
}

func (h TypedHole) message() string {
	expected := "cannot infer expected type"
	if h.Expected != nil {
		expected = "expected " + SourceType(h.Expected)
	}
	bindings := make([]string, 0, len(h.Scope))
	for _, b := range h.Scope {
		typ := "<unresolved>"
		if b.Type != nil {
			typ = SourceType(b.Type)
		}
		bindings = append(bindings, b.Name+": "+typ)
	}
	scope := "(none)"
	if len(bindings) > 0 {
		scope = strings.Join(bindings, ", ")
	}
	return "typed hole ?" + h.Name + ": " + expected + "; in scope: " + scope
}
