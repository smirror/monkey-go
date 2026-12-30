package object

import (
	"monkey-go/src/types"
	"slices"
	"strings"
)

// Enum owns an immutable ordered payload and its nominal declaration/tag.
// Payload types are checked by the source type checker, as for Record.
type Enum struct {
	layout  *types.Type
	variant string
	values  []Object
}

func NewEnum(layout *types.Type, variant string, values []Object) (*Enum, bool) {
	_, payload, ok := layout.VariantIndex(variant)
	if !ok || !types.Concrete(layout) || len(values) != len(payload) {
		return nil, false
	}
	for _, value := range values {
		if value == nil || value.Type() == NULL_OBJ || value.Type() == ERROR_OBJ {
			return nil, false
		}
	}
	return &Enum{layout: layout, variant: variant, values: slices.Clone(values)}, true
}

func (e *Enum) Type() ObjectType { return ENUM_OBJ }

// Parts returns the nominal identity, tag and an independent payload slice.
func (e *Enum) Parts() (*types.Type, string, []Object) {
	return e.layout, e.variant, slices.Clone(e.values)
}

func (e *Enum) Match(layout *types.Type, variant string) ([]Object, bool) {
	if !types.Equal(e.layout, layout) || e.variant != variant {
		return nil, false
	}
	return slices.Clone(e.values), true
}

func (e *Enum) Inspect() string {
	if e.layout.Kind() != types.Enum {
		return "<invalid enum>"
	}
	out := e.layout.EnumName() + "." + e.variant
	if len(e.values) == 0 {
		return out
	}
	items := make([]string, len(e.values))
	for i, value := range e.values {
		items[i] = value.Inspect()
	}
	return out + "(" + strings.Join(items, ", ") + ")"
}

func (c *valueComparison) enums(left, right *Enum) (bool, error) {
	if !types.Equal(left.layout, right.layout) || left.variant != right.variant {
		return false, nil
	}
	return c.sequences(left.values, right.values)
}
