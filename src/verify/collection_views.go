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

func (e *encoder) mapProjection(n *ast.CallExpression, r term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	switch name {
	case "keys", "values", "entries", "len":
		if e.layouts[r.typ.ID()].recursive {
			return e.recursiveMapProjection(name, r, t), nil
		}
		if types.ScalarBase(r.typ.Arguments()[0]).Kind() == types.Boolean {
			return e.boolMapProjection(name, r, t), nil
		}
		if support := e.mapSupports[r.value]; support != nil && support.views != nil {
			return e.symbolicMapProjection(name, r, t, support.views), nil
		}
		keys, err := e.orderedMapKeys(r)
		if err != nil {
			return term{}, unsupported(n, "unsupported collection method "+name+": "+err.Error())
		}
		return e.projectMap(name, r, t, keys), nil
	default:
		return term{}, unsupported(n, "unsupported collection method "+name)
	}
}

// Equal candidates are adjacent. Read the final entry once per distinct key,
// checking the outer Option tag even when the payload itself can be None.
func (e *encoder) projectMap(name string, r term, t *types.Type, keys []string) term {
	l := e.mapOption(r.typ)
	var parts []string
	for i, key := range keys {
		entry := app("select", r.value, key)
		present := l.test(1, entry)
		if i > 0 {
			present = all(present, app("distinct", keys[i-1], key))
		}
		if name == "len" {
			parts = append(parts, app("ite", present, "1", "0"))
			continue
		}
		item := e.mapItem(name, t, key, l.field(1, 0, entry))
		parts = append(parts, app("ite", present, app("seq.unit", item), app("as seq.empty", e.sort(t))))
	}
	if name == "len" {
		return e.result(t, sumMapSlots(parts), r.safe)
	}
	return e.result(t, sequenceUnits(e.sort(t), parts), r.safe)
}

func sumMapSlots(parts []string) string {
	switch len(parts) {
	case 0:
		return "0"
	case 1:
		return parts[0]
	default:
		return app("+", parts...)
	}
}

func (e *encoder) mapItem(name string, t *types.Type, key, value string) string {
	switch name {
	case "keys":
		return key
	case "entries":
		pair := e.layouts[t.Arguments()[0].ID()]
		return pair.construct(0, []string{key, value})
	default:
		return value
	}
}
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
