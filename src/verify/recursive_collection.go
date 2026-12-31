package verify

import (
	"fmt"
	"monkey-go/src/types"
	"slices"
)

// A Seq field referencing its enclosing datatype need not be accepted as
// well-founded by Z3. During declaration use ordinary datatypes throughout
// the cycle: Nil | Cons(element, tail) for arrays, and a pair of optional
// entries for Bool maps. Other maps stay as finite lists of entries.
// Group predicates check every element, including semantic equality.
func (e *encoder) registerStorage(t *types.Type, variants [][]*types.Type) {
	e.layouts[t.ID()] = layout{name: fmt.Sprintf("storage%d", len(e.layouts)), variants: variants}
}

type collectionCodec struct {
	storage, sort string
}

func (c collectionCodec) pack(value string) string {
	if c.storage == "" {
		return value
	}
	return app("pack"+c.storage, value)
}

func (c collectionCodec) unpack(value string) string {
	if c.storage == "" {
		return value
	}
	return app("unpack"+c.storage, value)
}

func (e *encoder) declareCodecs(group []pendingLayout) map[types.ID]collectionCodec {
	codecs := make(map[types.ID]collectionCodec)
	for _, m := range group {
		e.declareCodec(m.typ, codecs)
	}
	return codecs
}

// Array elements may themselves need conversion. Declare those codecs
// inside-out; a nominal element or an Option is already a datatype.
func (e *encoder) declareCodec(t *types.Type, codecs map[types.ID]collectionCodec) collectionCodec {
	t = types.ScalarBase(t)
	if c, ok := codecs[t.ID()]; ok {
		return c
	}
	l := e.layouts[t.ID()]
	if !l.recursive {
		return collectionCodec{sort: e.sort(t)}
	}
	if t.Kind() != types.Array && !boolMap(t) {
		return collectionCodec{sort: e.sort(t)}
	}
	c := collectionCodec{storage: l.name}
	if t.Kind() == types.Array {
		element := e.declareCodec(t.Arguments()[0], codecs)
		c.sort = app("Seq", element.sort)
		e.arrayCodec(l, c, element)
	} else {
		c.sort = app("Array", "Bool", e.sort(e.mapOptionType(t)))
		e.boolMapCodec(l, c)
	}
	codecs[t.ID()] = c
	return c
}

// These conversions terminate on a strictly shorter sequence / list.
// They have no depth bound and introduce no assumptions about the input.
func (e *encoder) arrayCodec(l layout, c, element collectionCodec) {
	length := app("seq.len", "s")
	tail := app("seq.extract", "s", "1", app("-", length, "1"))
	cons := l.construct(1, []string{element.pack(app("seq.nth", "s", "0")), c.pack(tail)})
	items := app("seq.++", app("seq.unit", element.unpack(l.field(1, 0, "x"))), c.unpack(l.field(1, 1, "x")))
	fmt.Fprintf(&e.out, "(define-fun-rec pack%s ((s %s)) %s %s)\n", l.name, c.sort, l.name, app("ite", app("=", length, "0"), l.ctor(0), cons))
	fmt.Fprintf(&e.out, "(define-fun-rec unpack%s ((x %s)) %s %s)\n", l.name, l.name, c.sort, app("ite", l.test(0, "x"), app("as seq.empty", c.sort), items))
}

func (e *encoder) boolMapCodec(l layout, c collectionCodec) {
	pair := l.construct(0, []string{app("select", "m", "false"), app("select", "m", "true")})
	base := app("(as const "+c.sort+")", l.field(0, 0, "x"))
	entries := app("store", base, "true", l.field(0, 1, "x"))
	fmt.Fprintf(&e.out, "(define-fun pack%s ((m %s)) %s %s)\n", l.name, c.sort, l.name, pair)
	fmt.Fprintf(&e.out, "(define-fun unpack%s ((x %s)) %s %s)\n", l.name, l.name, c.sort, entries)
}

// Once the physical predicates are complete, expose the usual sequence /
// map sorts. Only fields declared in this group need conversion.
func (e *encoder) exposeCollections(group []pendingLayout, codecs map[types.ID]collectionCodec) {
	if len(codecs) == 0 {
		return
	}
	for _, m := range group {
		l := e.layouts[m.typ.ID()]
		if c, ok := codecs[m.typ.ID()]; ok {
			l = layout{name: c.sort}
		} else {
			l.codecs = codecs
		}
		e.layouts[m.typ.ID()] = l
	}
}

func (l layout) codec(v, f int) collectionCodec {
	return l.codecs[types.ScalarBase(l.variants[v][f]).ID()]
}

func (l layout) packFields(v int, values []string) []string {
	out := slices.Clone(values)
	for f, value := range out {
		out[f] = l.codec(v, f).pack(value)
	}
	return out
}

// Validate physical children in the same mutually recursive group. Dense
// layouts keep their ordinary shape fields; only the data array is packed.
func (e *encoder) validStorage(t *types.Type, l layout) (string, error) {
	switch t.Kind() {
	case types.Matrix, types.Tensor:
		return e.validDense(t, "x")
	case types.HashMap:
		if !boolMap(t) {
			return e.validMapStorage(t, l)
		}
	case types.Array:
		valid, err := e.validFields(l, "x")
		return all(inRange(e.dataLength(t, "x"), types.I64), valid), err
	}
	return e.validFields(l, "x")
}

// Measure packed data with the same decoder used for ordinary field reads.
func (e *encoder) dataLength(t *types.Type, value string) string {
	if l := e.layouts[t.ID()]; l.recursive {
		value = app("unpack"+l.name, value)
	}
	return app("seq.len", value)
}

// Non-recursive alternatives in a recursive union still use SMT sequences.
// A quantified element check inside define-funs-rec can stall even on an
// empty witness in Z3 4.13. Instead consume one element per recursive call.
func (e *encoder) validSequenceStorage(t *types.Type, value string) (string, error) {
	length := inRange(app("seq.len", value), types.I64)
	step := e.arrayStep(t, "x")
	valid, err := e.valid(step.item, step.head)
	if err != nil || valid == "true" {
		return length, err
	}
	e.next++
	name := fmt.Sprintf("items%d", e.next)
	body := app("ite", step.empty, "true", all(valid, app(name, step.tail)))
	e.predicates.add(fmt.Sprintf("(%s ((x %s)) Bool)", name, e.sort(t)), body)
	return all(length, app(name, value)), nil
}
