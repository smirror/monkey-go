package types

import (
	"fmt"
	"slices"
)

// GenericNominalGroup reserves the identities of consecutive generic
// declarations before resolving any payload. Do not publish or inspect
// layouts until Seal succeeds; validation never unfolds a growing cycle.
type GenericNominalGroup struct {
	order   []*Nominal
	defined map[*Nominal]bool
	sealed  bool
}

func (g *GenericNominalGroup) Reserve(name string, kind Kind, params []*Type) (*Nominal, error) {
	if g.sealed {
		return nil, fmt.Errorf("generic nominal group already sealed")
	}
	if _, err := nominalParameters(name, params); err != nil {
		return nil, err
	}
	var id ID
	switch kind {
	case Struct:
		id = ID(fmt.Sprintf("struct#%d:%s", nextStruct.Add(1), name))
	case Enum:
		id = ID(fmt.Sprintf("enum#%d:%s", nextEnum.Add(1), name))
	default:
		return nil, fmt.Errorf("generic nominal group requires struct or enum")
	}
	n := &Nominal{id: id, kind: kind, name: name, parameters: slices.Clone(params)}
	if g.defined == nil {
		g.defined = make(map[*Nominal]bool)
	}
	g.defined[n] = false
	g.order = append(g.order, n)
	return n, nil
}

func (g *GenericNominalGroup) canDefine(n *Nominal, kind Kind) bool {
	defined, owned := g.defined[n]
	return !g.sealed && owned && !defined && n.kind == kind
}
func (g *GenericNominalGroup) DefineStruct(n *Nominal, fields []Field) error {
	if !g.canDefine(n, Struct) {
		return fmt.Errorf("invalid or repeated generic struct definition")
	}
	// Reuse validation of the existing host constructor. Only the reserved
	// family receives the validated layout; the temporary ID is discarded.
	checked, err := NewGenericStruct(n.name, n.parameters, fields)
	if err != nil {
		return err
	}
	n.fields = checked.fields
	g.defined[n] = true
	return nil
}
func (g *GenericNominalGroup) DefineEnum(n *Nominal, variants []Variant) error {
	if !g.canDefine(n, Enum) {
		return fmt.Errorf("invalid or repeated generic enum definition")
	}
	checked, err := NewGenericEnum(n.name, n.parameters, variants)
	if err != nil {
		return err
	}
	n.variants = checked.variants
	g.defined[n] = true
	return nil
}

func (g *GenericNominalGroup) Seal() error {
	return SealNominalGroups(&NominalGroup{}, g)
}

func (g *GenericNominalGroup) sealReservations() error {
	if g.sealed {
		return fmt.Errorf("generic nominal group already sealed")
	}
	g.sealed = true
	for _, n := range g.order {
		if !g.defined[n] {
			return fmt.Errorf("incomplete generic definition %s", n.name)
		}
	}
	return nil
}
