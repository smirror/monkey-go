package verify

import (
	"fmt"
	"monkey-go/src/types"
)

// Structural equality is independent of the encoding's type tags.
// Distinct fixed-width integers and floats may represent equal values;
// Option absence may inhabit both None and Option descriptors.
func (e *encoder) equalAcross(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	if err := e.charge(); err != nil {
		return "", err
	}
	if a.Kind() == types.Never || b.Kind() == types.Never {
		return "false", nil
	}
	if a.Kind() == types.Union || b.Kind() == types.Union {
		var cases []string
		for _, left := range e.unionCases(a, av) {
			for _, right := range e.unionCases(b, bv) {
				equal, err := e.equalAcross(left.typ, left.value, right.typ, right.value)
				if err != nil {
					return "", err
				}
				cases = append(cases, all(left.guard, right.guard, equal))
			}
		}
		return any(cases...), nil
	}
	if types.Equal(a, b) {
		return e.equalValue(a, av, bv)
	}
	if types.RuntimeNumeric(a) && types.RuntimeNumeric(b) {
		if a.Kind() == types.Integer && b.Kind() == types.Integer {
			return app("=", av, bv), nil
		}
		e.usesFloat = true
		return app("=", exactNumericReal(term{av, "true", a}), exactNumericReal(term{bv, "true", b})), nil
	}
	if a.Kind() == types.None && b.Kind() == types.Option {
		return e.layouts[b.ID()].test(0, bv), nil
	}
	if b.Kind() == types.None && a.Kind() == types.Option {
		return e.layouts[a.ID()].test(0, av), nil
	}
	if identityKind(a) != identityKind(b) {
		return "false", nil
	}
	switch a.Kind() {
	case types.Function, types.Quantified, types.Iterator:
		return app("=", av, bv), nil
	case types.Struct, types.Enum, types.Defined:
		// Nominal identity is part of runtime equality.
		return "false", nil
	case types.Option, types.Result:
		return e.equalTaggedAcross(a, av, b, bv)
	case types.Tuple:
		aa, ba := a.Arguments(), b.Arguments()
		if len(aa) != len(ba) {
			return "false", nil
		}
		al, bl := e.layouts[a.ID()], e.layouts[b.ID()]
		var equal []string
		for i, t := range aa {
			part, err := e.equalAcross(t, al.field(0, i, av), ba[i], bl.field(0, i, bv))
			if err != nil {
				return "", err
			}
			equal = append(equal, part)
		}
		return all(equal...), nil
	case types.HashMap:
		return e.equalMapsAcross(a, av, b, bv)
	case types.Array:
		if e.layouts[a.ID()].recursive || e.layouts[b.ID()].recursive {
			return "", fmt.Errorf("cross-type equality within recursive collection storage is unsupported")
		}
		return e.equalArraysAcross(a, av, b, bv)
	case types.Tensor:
		left, right := e.sequenceLayout(term{av, "true", a}), e.sequenceLayout(term{bv, "true", b})
		eq, err := e.equalAcross(left.dataType, left.data, right.dataType, right.data)
		if err != nil {
			return "", err
		}
		return all(app("=", left.shape, right.shape), eq), nil
	case types.Matrix:
		al, bl := e.layouts[a.ID()], e.layouts[b.ID()]
		equal, err := e.equalAcross(al.variants[0][2], al.field(0, 2, av), bl.variants[0][2], bl.field(0, 2, bv))
		if err != nil {
			return "", err
		}
		return all(app("=", al.field(0, 0, av), bl.field(0, 0, bv)), app("=", al.field(0, 1, av), bl.field(0, 1, bv)), equal), nil
	default:
		return "", fmt.Errorf("unsupported equality between %s and %s", a, b)
	}
}

func (e *encoder) equalTaggedAcross(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	al, bl := e.layouts[a.ID()], e.layouts[b.ID()]
	var cases []string
	for tag, fields := range al.variants {
		parts := []string{al.test(tag, av), bl.test(tag, bv)}
		for i, field := range fields {
			equal, err := e.equalAcross(field, al.field(tag, i, av), bl.variants[tag][i], bl.field(tag, i, bv))
			if err != nil {
				return "", err
			}
			parts = append(parts, equal)
		}
		cases = append(cases, all(parts...))
	}
	return any(cases...), nil
}

func (e *encoder) equalArraysAcross(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	inside, err := e.quantifiedIndex(av, func(i string) (string, error) {
		return e.equalAcross(a.Arguments()[0], app("seq.nth", av, i), b.Arguments()[0], app("seq.nth", bv, i))
	})
	if err != nil {
		return "", err
	}
	return all(app("=", app("seq.len", av), app("seq.len", bv)), inside), nil
}

func (e *encoder) recursiveBoolPair(t *types.Type) bool {
	return e.layouts[t.ID()].recursive && boolMap(t)
}

func (e *encoder) equalMapsAcross(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	// Before the storage codecs are exposed, Bool maps are pairs,
	// not SMT arrays or ordered entry lists.
	if e.recursiveBoolPair(a) || e.recursiveBoolPair(b) {
		return "", fmt.Errorf("cross-type equality within recursive Bool storage is unsupported")
	}
	leftMap, rightMap := e.layouts[a.ID()], e.layouts[b.ID()]
	ak, bk := a.Arguments()[0], b.Arguments()[0]
	sharedIdentity := types.Equal(ak, bk) || (ak.Kind() != types.Defined && bk.Kind() != types.Defined && e.sort(ak) == e.sort(bk))
	if sharedIdentity {
		// Integer keys of different widths share the same exact numeric
		// key identity, and out-of-domain keys are canonical absence.
		return e.quantifyMapKey(a, func(k string) (string, error) {
			return e.equalAcross(e.mapOptionType(a), leftMap.mapRead(av, k), e.mapOptionType(b), rightMap.mapRead(bv, k))
		})
	}
	// Bool and integer keys have disjoint runtime hash identities.
	left, err := e.quantifyMapKey(a, func(k string) (string, error) { return e.mapOption(a).test(0, leftMap.mapRead(av, k)), nil })
	if err != nil {
		return "", err
	}
	right, err := e.quantifyMapKey(b, func(k string) (string, error) { return e.mapOption(b).test(0, rightMap.mapRead(bv, k)), nil })
	if err != nil {
		return "", err
	}
	return all(left, right), nil
}
