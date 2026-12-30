package object

import (
	"monkey-go/src/types"
	"slices"
	"strings"
)

// Record stores an immutable nominal layout and its values in layout
// order. No language operation can mutate this storage directly.
type Record struct {
	layout *types.Type
	values []Object
}

func NewRecord(layout *types.Type, values []Object) (*Record, bool) {
	if layout.Kind() != types.Struct || !types.Concrete(layout) || len(layout.Fields()) != len(values) {
		return nil, false
	}
	for _, value := range values {
		if value == nil || value.Type() == NULL_OBJ {
			return nil, false
		}
	}
	return &Record{layout: layout, values: slices.Clone(values)}, true
}

func (r *Record) Type() ObjectType { return RECORD_OBJ }

func (r *Record) Get(name string) (Object, bool) {
	index, _, ok := r.layout.FieldIndex(name)
	if !ok {
		return nil, false
	}
	return r.values[index], true
}

// With replaces one field in a new record, preserving the nominal layout.
// The payload type is checked by the source type checker, as for NewRecord.
func (r *Record) With(name string, value Object) (*Record, bool) {
	if r.layout.IsModuleNamespace() {
		return nil, false
	}
	index, _, ok := r.layout.FieldIndex(name)
	if !ok || value == nil || value.Type() == NULL_OBJ || value.Type() == ERROR_OBJ {
		return nil, false
	}
	values := slices.Clone(r.values)
	values[index] = value
	return &Record{layout: r.layout, values: values}, true
}

func (r *Record) Inspect() string {
	fields := r.layout.Fields()
	items := make([]string, len(fields))
	for i, field := range fields {
		items[i] = field.Name + ": " + r.values[i].Inspect()
	}
	return r.layout.StructName() + " {" + strings.Join(items, ", ") + "}"
}

func (c *valueComparison) records(left, right *Record) (bool, error) {
	if !types.Equal(left.layout, right.layout) {
		return false, nil
	}
	return c.sequences(left.values, right.values)
}

func (r *Record) HasLayout(layout *types.Type) bool { return types.Equal(r.layout, layout) }
