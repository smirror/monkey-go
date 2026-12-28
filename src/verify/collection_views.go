package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Both equations specify the fresh output, not a restriction on the input:
// the reverse exists and is unique for every finite sequence. Use SMT identity
// for copying elements, retaining the sign of zero and the original tags.
func (e *encoder) reverseArray(r term) (term, error) {
	e.next++
	name := fmt.Sprintf("reversed%d", e.next)
	length := app("seq.len", r.value)
	items, err := e.quantifiedIndex(r.value, func(i string) (string, error) {
		j := app("-", length, "1", i)
		return app("=", app("seq.nth", name, i), app("seq.nth", r.value, j)), nil
	})
	if err != nil {
		return term{}, err
	}
	rule := all(app("=", app("seq.len", name), length), items)
	fmt.Fprintf(&e.out, "(declare-const %s %s)\n(assert %s)\n", name, e.sort(r.typ), rule)
	return e.sameShape(term{name, r.safe, r.typ}, r), nil
}

// Enumerate the entire checked key domain in canonical order. An entry
// containing Option.None contributes a slot just like any other payload.
func (e *encoder) boolMapProjection(name string, r term, t *types.Type) term {
	l := e.mapOption(r.typ)
	var parts []string
	for _, key := range []string{"false", "true"} {
		entry := app("select", r.value, key)
		present := l.test(1, entry)
		if name == "len" {
			parts = append(parts, app("ite", present, "1", "0"))
			continue
		}
		item := l.field(1, 0, entry)
		switch name {
		case "keys":
			item = key
		case "entries":
			pair := e.layouts[t.Arguments()[0].ID()]
			item = pair.construct(0, []string{key, item})
		}
		parts = append(parts, app("ite", present, app("seq.unit", item), app("as seq.empty", e.sort(t))))
	}
	if name == "len" {
		return e.result(t, app("+", parts...), r.safe)
	}
	return e.result(t, app("seq.++", parts...), r.safe)
}

func (e *encoder) linearSlice(n *ast.SliceExpression, t *types.Type, env bindings) (term, error) {
	if n.Indexed() || n.Columns != nil || (t.Kind() != types.Array && t.Kind() != types.String) {
		return term{}, unsupported(n, "slice requires a direct Array or String receiver")
	}
	r, err := e.expression(n.Left, env)
	if err != nil {
		return term{}, err
	}
	if !types.Equal(r.typ, t) {
		return term{}, unsupported(n, "slice receiver type")
	}
	data := r.value
	if t.Kind() == types.String {
		data = e.textUnits(data)
	}
	length := e.define("Int", app("seq.len", data))
	bounds := []string{"0", length}
	safe := r.safe
	for i, expr := range n.Bounds() {
		if expr == nil {
			continue
		}
		v, err := e.expression(expr, env)
		if err != nil {
			return term{}, err
		}
		if !types.Equal(v.typ, types.I64) {
			return term{}, unsupported(expr, "slice endpoint must be i64")
		}
		safe = all(safe, v.safe)
		p, _ := position(length, v.value)
		bounds[i] = e.define("Int", app("ite", app("<", p, "0"), "0", app("ite", app(">", p, length), length, p)))
	}
	// seq.extract returns empty for a non-positive count, including reversed bounds.
	value := app("seq.extract", data, bounds[0], app("-", bounds[1], bounds[0]))
	if t.Kind() == types.String {
		// Unlike indexing, the runtime materializes []rune, so invalid
		// one-byte units become U+FFFD when encoded back to UTF-8.
		value = app("joinRunes", value)
	}
	return e.result(t, value, safe), nil
}
