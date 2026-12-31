package types

import (
	"fmt"
	"slices"
)

// NominalGroup is a private construction transaction for a consecutive
// group of non-generic nominal declarations. Reserve all identities, then
// define all layouts, then Seal. Descriptors returned by Reserve must not
// be published or used for value construction until Seal succeeds.
// The checker discards the entire group on any diagnostic. A successfully
// sealed group's descriptors are immutable, including recursive edges.
type NominalGroup struct {
	order   []*Type
	defined map[*Type]bool
	sealed  bool
}

func (g *NominalGroup) Reserve(name string, kind Kind) (*Type, error) {
	if g.sealed || name == "" {
		return nil, fmt.Errorf("invalid nominal reservation")
	}
	var id ID
	switch kind {
	case Struct:
		id = ID(fmt.Sprintf("struct#%d:%s", nextStruct.Add(1), name))
	case Enum:
		id = ID(fmt.Sprintf("enum#%d:%s", nextEnum.Add(1), name))
	default:
		return nil, fmt.Errorf("recursive group requires struct or enum")
	}
	t := &Type{kind: kind, id: id, structName: name}
	if g.defined == nil {
		g.defined = make(map[*Type]bool)
	}
	g.defined[t] = false
	g.order = append(g.order, t)
	return t, nil
}

func (g *NominalGroup) canDefine(t *Type, kind Kind) bool {
	defined, owned := g.defined[t]
	return !g.sealed && owned && !defined && t.Kind() == kind
}
func (g *NominalGroup) DefineStruct(t *Type, fields []Field) error {
	if !g.canDefine(t, Struct) {
		return fmt.Errorf("invalid or repeated struct definition")
	}
	if err := validateStructFields(fields); err != nil {
		return err
	}
	t.fields = slices.Clone(fields)
	g.defined[t] = true
	return nil
}
func (g *NominalGroup) DefineEnum(t *Type, variants []Variant) error {
	if !g.canDefine(t, Enum) {
		return fmt.Errorf("invalid or repeated enum definition")
	}
	if err := validateVariants(variants); err != nil {
		return err
	}
	t.variants = cloneVariants(variants)
	g.defined[t] = true
	return nil
}

// Seal computes the least fixed point of finite-value inhabitance. Unlike
// memory-layout size, a recursive nominal can be inhabited even without an
// explicit pointer: the runtime already boxes aggregates. Empty Array/Map,
// None, or an enum base case terminate the construction. Matrix and
// positive-rank Tensor admit empty dimensions.
// A fixed rank-zero Tensor requires one element. Preserve
// existing nonrecursive Never-bearing layouts, but reject uninhabited
// recursive declarations.
func (g *NominalGroup) Seal() error {
	if err := g.sealReservations(); err != nil {
		return err
	}
	return validateFiniteRecursive(g.order, false)
}

func (g *NominalGroup) sealReservations() error {
	if g.sealed {
		return fmt.Errorf("nominal group already sealed")
	}
	g.sealed = true
	for _, t := range g.order {
		if !g.defined[t] {
			return fmt.Errorf("incomplete nominal definition %s", t.structName)
		}
	}
	return nil
}

// Parameters are abstract inhabited types while checking a generic
// declaration. Explicit Never applications retain the existing empty
// type semantics; this check rejects structurally uninhabitable cycles.
func validateFiniteRecursive(roots []*Type, abstract bool) error {
	graph, err := collectLayouts(roots, maxRecursiveLayoutNodes)
	if err != nil {
		return err
	}
	finite := make(map[ID]bool, len(graph))
	for changed := true; changed; {
		changed = false
		for id, t := range graph {
			if !finite[id] && finiteStep(t, finite, abstract) {
				finite[id] = true
				changed = true
			}
		}
	}
	for _, t := range roots {
		if !finite[t.ID()] && requiresFiniteRoot(t) {
			return fmt.Errorf("recursive type %s cannot construct a finite value", t.structName)
		}
	}
	return nil
}

// Identity, solver and substitution walks intentionally do not follow
// closed nominal fields. Layout-specific walks must handle cycles.
func layoutChildren(t *Type) []*Type {
	t.materializeLayout()
	children := slices.Clone(t.args)
	for _, p := range t.params {
		children = append(children, p.Type)
	}
	for _, f := range t.fields {
		children = append(children, f.Type)
	}
	for _, v := range t.variants {
		children = append(children, v.Payload...)
	}
	return children
}
func recursiveLayout(root *Type) bool {
	seen := make(map[ID]bool)
	var visit func(*Type) bool
	visit = func(t *Type) bool {
		if t == nil {
			return false
		}
		if t.ID() == root.ID() {
			return true
		}
		if seen[t.ID()] {
			return false
		}
		seen[t.ID()] = true
		return slices.ContainsFunc(layoutChildren(t), visit)
	}
	return slices.ContainsFunc(layoutChildren(root), visit)
}
func finiteStep(t *Type, finite map[ID]bool, abstract bool) bool {
	t.materializeLayout()
	switch t.Kind() {
	case Invalid, Never:
		return false
	case Variable:
		return abstract
	case Struct:
		return finiteFields(t.fields, finite)
	case Enum:
		return finiteVariants(t.variants, finite)
	case Tensor:
		return finiteTensor(t, finite)
	case Tuple:
		return finiteProduct(t.args, finite)
	case Result, Union:
		return slices.ContainsFunc(t.args, func(a *Type) bool { return finite[a.ID()] })
	default:
		// Primitive values, empty Array/HashMap, None/Option, and
		// callable values (their bodies need not terminate) are inhabited.
		return true
	}
}
func finiteFields(fields []Field, finite map[ID]bool) bool {
	for _, field := range fields {
		if !finite[field.Type.ID()] {
			return false
		}
	}
	return true
}

func finiteVariants(variants []Variant, finite map[ID]bool) bool {
	return slices.ContainsFunc(variants, func(v Variant) bool {
		return finiteProduct(v.Payload, finite)
	})
}

func finiteTensor(t *Type, finite map[ID]bool) bool {
	if rank, known := t.SequenceRank(); known && rank == 0 {
		return finiteProduct(t.args, finite)
	}
	return true
}

func finiteProduct(args []*Type, finite map[ID]bool) bool {
	for _, a := range args {
		if !finite[a.ID()] {
			return false
		}
	}
	return true
}
