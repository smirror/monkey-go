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
	if types.Equal(a, b) {
		return e.equalValue(a, av, bv)
	}
	if a.Kind() == types.Union || b.Kind() == types.Union {
		return e.equalUnionCases(a, av, b, bv)
	}
	return e.equalDistinct(term{av, "true", a}, term{bv, "true", b})
}

func (e *encoder) equalDistinct(a, b term) (string, error) {
	if types.RuntimeNumeric(a.typ) && types.RuntimeNumeric(b.typ) {
		return e.equalNumbers(a, b), nil
	}
	if a.typ.Kind() == types.None && b.typ.Kind() == types.Option {
		return e.layouts[b.typ.ID()].test(0, b.value), nil
	}
	if b.typ.Kind() == types.None && a.typ.Kind() == types.Option {
		return e.layouts[a.typ.ID()].test(0, a.value), nil
	}
	if identityKind(a.typ) != identityKind(b.typ) {
		return "false", nil
	}
	return e.equalLikeKind(a, b)
}

func (e *encoder) equalNumbers(a, b term) string {
	if a.typ.Kind() == types.Integer && b.typ.Kind() == types.Integer {
		return app("=", a.value, b.value)
	}
	e.usesFloat = true
	return app("=", exactNumericReal(a), exactNumericReal(b))
}

func (e *encoder) equalLikeKind(a, b term) (string, error) {
	switch a.typ.Kind() {
	case types.Function, types.Quantified, types.Iterator:
		return app("=", a.value, b.value), nil
	case types.Struct, types.Enum, types.Defined:
		// Nominal identity is part of runtime equality.
		return "false", nil
	case types.Option, types.Result, types.Tuple:
		return e.equalTaggedAcross(a.typ, a.value, b.typ, b.value)
	case types.HashMap:
		return e.equalMapsAcross(a, b)
	case types.Array:
		return e.equalArraysAcross(a, b)
	case types.Matrix, types.Tensor:
		return e.equalDenseAcross(a, b)
	default:
		return "", fmt.Errorf("unsupported equality between %s and %s", a.typ, b.typ)
	}
}

func (e *encoder) equalDenseAcross(a, b term) (string, error) {
	left, right := e.sequenceLayout(a), e.sequenceLayout(b)
	eq, err := e.equalAcross(left.dataType, left.data, right.dataType, right.data)
	if err != nil {
		return "", err
	}
	return all(app("=", left.shape, right.shape), eq), nil
}

func (e *encoder) equalUnionCases(a *types.Type, av string, b *types.Type, bv string) (string, error) {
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

func (e *encoder) equalTaggedAcross(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	al, bl := e.layouts[a.ID()], e.layouts[b.ID()]
	var cases []string
	for tag, fields := range al.variants {
		if len(fields) != len(bl.variants[tag]) {
			return "false", nil
		}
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

func (e *encoder) equalArraysAcross(a, b term) (string, error) {
	if e.layouts[a.typ.ID()].recursive || e.layouts[b.typ.ID()].recursive {
		return e.equalArrayStorage(a, b)
	}
	inside, err := e.quantifiedIndex(a.value, func(i string) (string, error) {
		return e.equalAcross(a.typ.Arguments()[0], app("seq.nth", a.value, i), b.typ.Arguments()[0], app("seq.nth", b.value, i))
	})
	if err != nil {
		return "", err
	}
	return all(app("=", app("seq.len", a.value), app("seq.len", b.value)), inside), nil
}

func (e *encoder) equalMapsAcross(a, b term) (string, error) {
	ak, bk := a.typ.Arguments()[0], b.typ.Arguments()[0]
	if !e.sharedMapKeys(ak, bk) {
		// Disjoint key identities can agree only at the two empty maps.
		return all(e.emptyMapStorage(a.typ, a.value), e.emptyMapStorage(b.typ, b.value)), nil
	}
	if boolMap(a.typ) {
		return e.equalBoolMaps(a.typ, a.value, b.typ, b.value)
	}
	leftMap, rightMap := e.layouts[a.typ.ID()], e.layouts[b.typ.ID()]
	if e.predicates != nil {
		if leftMap.recursive {
			return e.equalMapStorage(a, b)
		}
		if rightMap.recursive {
			return e.equalMapStorage(b, a)
		}
	}
	// Integer keys of different widths share the same exact numeric
	// key identity, and out-of-domain keys are canonical absence.
	return e.quantifyMapKey(a.typ, func(k string) (string, error) {
		return e.equalAcross(e.mapOptionType(a.typ), leftMap.mapRead(a.value, k), e.mapOptionType(b.typ), rightMap.mapRead(b.value, k))
	})
}

func (e *encoder) sharedMapKeys(a, b *types.Type) bool {
	if a.Kind() == types.Defined || b.Kind() == types.Defined {
		return types.Equal(a, b)
	}
	return e.sort(a) == e.sort(b)
}
