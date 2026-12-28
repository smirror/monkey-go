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
	return e.equalDistinct(a, av, b, bv)
}

func (e *encoder) equalDistinct(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	if types.RuntimeNumeric(a) && types.RuntimeNumeric(b) {
		return e.equalNumbers(a, av, b, bv), nil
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
	return e.equalLikeKind(a, av, b, bv)
}

func (e *encoder) equalNumbers(a *types.Type, av string, b *types.Type, bv string) string {
	if a.Kind() == types.Integer && b.Kind() == types.Integer {
		return app("=", av, bv)
	}
	e.usesFloat = true
	return app("=", exactNumericReal(term{av, "true", a}), exactNumericReal(term{bv, "true", b}))
}

func (e *encoder) equalLikeKind(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	switch a.Kind() {
	case types.Function, types.Quantified, types.Iterator:
		return app("=", av, bv), nil
	case types.Struct, types.Enum, types.Defined:
		// Nominal identity is part of runtime equality.
		return "false", nil
	case types.Option, types.Result, types.Tuple:
		return e.equalTaggedAcross(a, av, b, bv)
	case types.HashMap:
		return e.equalMapsAcross(a, av, b, bv)
	case types.Array:
		return e.equalArraysAcross(a, av, b, bv)
	case types.Matrix, types.Tensor:
		return e.equalDenseAcross(term{av, "true", a}, term{bv, "true", b})
	default:
		return "", fmt.Errorf("unsupported equality between %s and %s", a, b)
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

func (e *encoder) equalArraysAcross(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	if e.layouts[a.ID()].recursive || e.layouts[b.ID()].recursive {
		return e.equalArrayStorage(term{av, "true", a}, term{bv, "true", b})
	}
	inside, err := e.quantifiedIndex(av, func(i string) (string, error) {
		return e.equalAcross(a.Arguments()[0], app("seq.nth", av, i), b.Arguments()[0], app("seq.nth", bv, i))
	})
	if err != nil {
		return "", err
	}
	return all(app("=", app("seq.len", av), app("seq.len", bv)), inside), nil
}

func (e *encoder) equalMapsAcross(a *types.Type, av string, b *types.Type, bv string) (string, error) {
	ak, bk := a.Arguments()[0], b.Arguments()[0]
	if !e.sharedMapKeys(ak, bk) {
		// Disjoint key identities can agree only at the two empty maps.
		return all(e.emptyMapStorage(a, av), e.emptyMapStorage(b, bv)), nil
	}
	if boolMap(a) {
		return e.equalBoolMaps(a, av, b, bv)
	}
	leftMap, rightMap := e.layouts[a.ID()], e.layouts[b.ID()]
	if e.predicates != nil {
		if leftMap.recursive {
			return e.equalMapStorage(term{av, "true", a}, term{bv, "true", b})
		}
		if rightMap.recursive {
			return e.equalMapStorage(term{bv, "true", b}, term{av, "true", a})
		}
	}
	// Integer keys of different widths share the same exact numeric
	// key identity, and out-of-domain keys are canonical absence.
	return e.quantifyMapKey(a, func(k string) (string, error) {
		return e.equalAcross(e.mapOptionType(a), leftMap.mapRead(av, k), e.mapOptionType(b), rightMap.mapRead(bv, k))
	})
}

func (e *encoder) sharedMapKeys(a, b *types.Type) bool {
	if a.Kind() == types.Defined || b.Kind() == types.Defined {
		return types.Equal(a, b)
	}
	return e.sort(a) == e.sort(b)
}
