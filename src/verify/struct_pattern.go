package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Resolve by the checked nominal type and declared field positions, not
// source order or textual names of nominal declarations. Omitted fields
// need no selectors. In a union, unrelated alternatives simply do not match.
func (e *encoder) structPattern(p *ast.Pattern, t *types.Type, value string, env bindings) (string, error) {
	if t.Kind() != types.Struct || !types.Equal(t, e.nodeType(p.StructType)) {
		return "false", nil
	}
	l := e.layouts[t.ID()]
	parts := []string{l.test(0, value)}
	for i, name := range p.FieldNames {
		f, typ, ok := t.FieldIndex(name.Literal)
		if !ok {
			return "", unsupported(p, "unknown struct pattern field")
		}
		part, err := e.pattern(p.Elements[i], typ, l.field(0, f, value), env)
		if err != nil {
			return "", err
		}
		parts = append(parts, part)
	}
	return all(parts...), nil
}

// A let pattern is checked as irrefutable. Preserve the initializer's
// safety and require successful decomposition before subsequent reads.
func (e *encoder) immutableDestructure(n *ast.DestructureStatement, env bindings) (term, error) {
	if n.Mutable {
		return term{}, unsupported(n, "mutable destructuring")
	}
	if !n.Pattern.IsDestructure() {
		return term{}, unsupported(n, "refutable destructuring")
	}
	value, err := e.expression(n.Value, env)
	if err != nil {
		return term{}, err
	}
	condition, err := e.pattern(n.Pattern, value.typ, value.value, env)
	if err != nil {
		return term{}, err
	}
	value.safe = all(value.safe, condition)
	return value, nil
}
