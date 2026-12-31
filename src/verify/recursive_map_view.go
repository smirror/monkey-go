package verify

import (
	"fmt"
	"monkey-go/src/types"
)

// The storage invariant gives each present key exactly one node, in the
// runtime order. Traverse to the empty constructor, not a bounded prefix.
func (e *encoder) recursiveMapProjection(name string, r term, t *types.Type) term {
	l := e.layouts[r.typ.ID()]
	e.next++
	fn := fmt.Sprintf("view%d", e.next)
	sort := e.sort(t)
	rest := app(fn, l.field(1, 2, "m"))
	empty, step := "0", app("+", "1", rest)
	if name != "len" {
		empty = app("as seq.empty", sort)
		item := e.recursiveMapItem(name, r.typ, t)
		step = app("seq.++", app("seq.unit", item), rest)
	}
	body := app("ite", l.test(0, "m"), empty, step)
	fmt.Fprintf(&e.out, "(define-fun-rec %s ((m %s)) %s %s)\n", fn, l.name, sort, body)
	return e.result(t, app(fn, r.value), r.safe)
}

func (e *encoder) recursiveMapItem(name string, source, output *types.Type) string {
	l := e.layouts[source.ID()]
	key := l.field(1, 0, "m")
	if name == "keys" {
		return key
	}
	// Unwrap only the membership tag, not an optional stored payload.
	value := e.mapOption(source).field(1, 0, l.field(1, 1, "m"))
	if name == "entries" {
		pair := e.layouts[output.Arguments()[0].ID()]
		return pair.construct(0, []string{key, value})
	}
	return value
}
