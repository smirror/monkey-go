package verify

import (
	"fmt"
	"monkey-go/src/types"
)

type storageStep struct {
	empty, head, tail string
	item              *types.Type
}

func (e *encoder) arrayStep(t *types.Type, s string) storageStep {
	item := t.Arguments()[0]
	if l := e.layouts[t.ID()]; l.recursive {
		return storageStep{l.test(0, s), l.field(1, 0, s), l.field(1, 1, s), item}
	}
	n := app("seq.len", s)
	return storageStep{app("=", n, "0"), app("seq.nth", s, "0"), app("seq.extract", s, "1", app("-", n, "1")), item}
}

func (e *encoder) equalArrayStorage(a, b term) (string, error) {
	return e.zipStorage(a, b, e.arrayStep(a.typ, "x"), e.arrayStep(b.typ, "y"))
}

// The left list has distinct, present keys. Compare each entry with the
// corresponding lookup on the right and remove that key. Requiring an empty
// remainder also detects keys present only on the right, even for SMT arrays.
func (e *encoder) equalMapStorage(a, b term) (string, error) {
	left, right := e.layouts[a.typ.ID()], e.layouts[b.typ.ID()]
	key := left.field(1, 0, "x")
	x := storageStep{left.test(0, "x"), left.field(1, 1, "x"), left.field(1, 2, "x"), e.mapOptionType(a.typ)}
	rest := right.mapWrite("y", key, e.mapOption(b.typ).ctor(0))
	y := storageStep{e.emptyMapStorage(b.typ, "y"), right.mapRead("y", key), rest, e.mapOptionType(b.typ)}
	return e.zipStorage(a, b, x, y)
}

// At least one operand is a finite list. Every recursive call takes its
// strict tail; the head comparison may itself refer to this datatype group.
func (e *encoder) zipStorage(a, b term, x, y storageStep) (string, error) {
	head, err := e.equalAcross(x.item, x.head, y.item, y.head)
	if err != nil {
		return "", err
	}
	e.next++
	name := fmt.Sprintf("zip%d", e.next)
	next := all(head, app(name, x.tail, y.tail))
	// Only arrays require a second nonempty check before reading the head.
	// A map lookup is total: a missing key fails the membership comparison.
	if b.typ.Kind() == types.Array {
		next = app("ite", y.empty, "false", next)
	}
	body := app("ite", x.empty, y.empty, next)
	e.predicates.add(fmt.Sprintf("(%s ((x %s) (y %s)) Bool)", name, e.sort(a.typ), e.sort(b.typ)), body)
	return app(name, a.value, b.value), nil
}

func (e *encoder) emptyMapStorage(t *types.Type, value string) string {
	l, opt := e.layouts[t.ID()], e.mapOption(t)
	if l.recursive && boolMap(t) {
		return all(opt.test(0, l.field(0, 0, value)), opt.test(0, l.field(0, 1, value)))
	}
	return app("=", value, l.mapEmpty(opt))
}

func (l layout) boolEntry(value string, slot int) string {
	if l.recursive {
		return l.field(0, slot, value)
	}
	return l.mapRead(value, []string{"false", "true"}[slot])
}

// Compare both membership tags as well as their payloads. A stored None
// and a missing key have different outer tags.
func (e *encoder) equalBoolMaps(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	left, right := e.layouts[a.ID()], e.layouts[b.ID()]
	var entries []string
	for i := range 2 {
		equal, err := e.equalAcross(e.mapOptionType(a), left.boolEntry(av, i), e.mapOptionType(b), right.boolEntry(bv, i))
		if err != nil {
			return "", err
		}
		entries = append(entries, equal)
	}
	return all(entries...), nil
}
