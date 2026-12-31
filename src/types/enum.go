package types

import (
	"fmt"
	"slices"
	"sync/atomic"
)

type Variant struct {
	Name    string
	Payload []*Type
}

var nextEnum atomic.Uint64

// NewEnum defines a closed nominal tagged sum. Declaration identity is
// distinct even when two declarations have identical names and variants.
func NewEnum(name string, variants []Variant) (*Type, error) {
	if name == "" {
		return nil, fmt.Errorf("enum requires a name and at least one variant")
	}
	if err := validateVariants(variants); err != nil {
		return nil, err
	}
	id := ID(fmt.Sprintf("enum#%d:%s", nextEnum.Add(1), name))
	return &Type{kind: Enum, id: id, structName: name, variants: cloneVariants(variants)}, nil
}

func validateVariants(variants []Variant) error {
	if len(variants) == 0 {
		return fmt.Errorf("enum requires a name and at least one variant")
	}
	seen := make(map[string]bool)
	for _, variant := range variants {
		if variant.Name == "" || seen[variant.Name] {
			return fmt.Errorf("duplicate or empty enum variant %s", variant.Name)
		}
		for _, payload := range variant.Payload {
			if !Concrete(payload) || !availableDescriptor(payload) {
				return fmt.Errorf("variant %s must have closed supported payload types", variant.Name)
			}
		}
		seen[variant.Name] = true
	}
	return nil
}

func cloneVariants(variants []Variant) []Variant {
	out := slices.Clone(variants)
	for i := range out {
		out[i].Payload = slices.Clone(out[i].Payload)
	}
	return out
}

func (t *Type) EnumName() string {
	if t.Kind() != Enum {
		return ""
	}
	return t.structName
}

func (t *Type) Variants() []Variant {
	if t.Kind() != Enum {
		return nil
	}
	t.materializeLayout()
	return cloneVariants(t.variants)
}

func (t *Type) VariantIndex(name string) (int, []*Type, bool) {
	if t.Kind() == Enum {
		t.materializeLayout()
		for i, variant := range t.variants {
			if variant.Name == name {
				return i, slices.Clone(variant.Payload), true
			}
		}
	}
	return 0, nil, false
}
