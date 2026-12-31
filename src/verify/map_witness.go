package verify

import (
	"fmt"
	"monkey-go/src/types"
)

// Consume one present key per step in strict runtime order. Ending on the
// empty map excludes omissions, and removing each key excludes duplicates.
// Every finite input therefore has a unique witness, with no size bound.
// Avoid quantified seq.contains over nested sequences: Z3 4.13.3 can
// report unsat even for a nonempty String-map counterexample.
func (e *encoder) mapKeyWitness(r term) string {
	e.next++
	keys := fmt.Sprintf("mapKeys%d", e.next)
	key := types.ScalarBase(r.typ.Arguments()[0])
	check := fmt.Sprintf("mapCheck%d", e.next)
	fmt.Fprintf(&e.out, "(declare-const %s (Seq %s))\n", keys, e.sort(key))
	opt := e.mapOption(r.typ)
	empty := app("(as const "+e.sort(r.typ)+")", opt.ctor(0))
	length := app("seq.len", keys)
	i := app("-", length, "n")
	next := app("+", i, "1")
	a, b := app("seq.nth", keys, i), app("seq.nth", keys, next)
	less := app("<", a, b)
	if key.Kind() == types.String {
		less = all(app("distinct", a, b), e.mapBytesOrdered(a, b))
	}
	present := opt.test(1, app("select", "m", a))
	more := app(check, app("-", "n", "1"), app("store", "m", a, opt.ctor(0)))
	step := all(present, app("=>", app(">", "n", "1"), less), more)
	body := app("ite", app("<=", "n", "0"), app("=", "m", empty), step)
	fmt.Fprintf(&e.out, "(define-fun-rec %s ((n Int) (m %s)) Bool %s)\n", check, e.sort(r.typ), body)
	fmt.Fprintf(&e.out, "(assert %s)\n", app(check, length, r.value))
	return keys
}

func (e *encoder) symbolicMapProjection(name string, r term, t *types.Type, views map[string]string) term {
	if views["keys"] == "" {
		views["keys"] = e.mapKeyWitness(r)
	}
	keys := views["keys"]
	if name == "len" {
		return e.result(t, app("seq.len", keys), r.safe)
	}
	if views[name] == "" {
		views[name] = e.mapItemWitness(name, r, t, keys)
	}
	return term{views[name], r.safe, t}
}

// Check exactly the same indices as the key witness. The remaining count n
// decreases to zero, and SMT identity copies the entire payload (including
// Option tags and signed zero). Keep every use of n inside its definition.
func (e *encoder) mapItemWitness(name string, r term, t *types.Type, keys string) string {
	e.next++
	items := fmt.Sprintf("mapItems%d", e.next)
	check := fmt.Sprintf("mapItemsCheck%d", e.next)
	i := app("-", app("seq.len", keys), "n")
	key := app("seq.nth", keys, i)
	value := e.mapOption(r.typ).field(1, 0, app("select", r.value, key))
	item := e.mapItem(name, t, key, value)
	step := all(app("=", app("seq.nth", items, i), item), app(check, app("-", "n", "1")))
	body := app("ite", app("<=", "n", "0"), "true", step)
	fmt.Fprintf(&e.out, "(declare-const %s %s)\n(define-fun-rec %s ((n Int)) Bool %s)\n", items, e.sort(t), check, body)
	rule := app(check, app("seq.len", keys))
	length := app("=", app("seq.len", items), app("seq.len", keys))
	fmt.Fprintf(&e.out, "(assert %s)\n", all(length, rule))
	return items
}
