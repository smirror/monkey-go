package object

import (
	"fmt"
	"monkey-go/src/diagnostic"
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
	record, failure := NewCheckedRecord(layout, values)
	return record, failure == nil
}

func validRecordLayout(layout *types.Type, count int) bool {
	if layout.Kind() != types.Struct || !types.Concrete(layout) {
		return false
	}
	return len(layout.Fields()) == count
}

func validRecordField(value Object) bool {
	return value != nil && value.Type() != NULL_OBJ
}

// NewCheckedRecord also reports runtime shape failures to both engines.
func NewCheckedRecord(layout *types.Type, values []Object) (*Record, *Error) {
	if !validRecordLayout(layout, len(values)) {
		return nil, &Error{Kind: diagnostic.Runtime, Message: "invalid checked record layout"}
	}
	for i, value := range values {
		if !validRecordField(value) {
			return nil, &Error{Kind: diagnostic.Runtime, Message: "invalid checked record layout"}
		}
		if failure := checkFieldShape(layout, i, value); failure != nil {
			return nil, failure
		}
	}
	return &Record{layout: layout, values: slices.Clone(values)}, nil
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
	record, failure := r.WithChecked(name, value)
	return record, failure == nil
}

// WithChecked enforces the same invariant when rebuilding an update path.
func (r *Record) WithChecked(name string, value Object) (*Record, *Error) {
	index, _, ok := r.layout.FieldIndex(name)
	if !ok || r.layout.IsModuleNamespace() {
		return nil, &Error{Kind: diagnostic.Runtime, Message: "invalid record update value"}
	}
	if !validRecordField(value) || value.Type() == ERROR_OBJ {
		return nil, &Error{Kind: diagnostic.Runtime, Message: "invalid record update value"}
	}
	if failure := checkFieldShape(r.layout, index, value); failure != nil {
		return nil, failure
	}
	values := slices.Clone(r.values)
	values[index] = value
	return &Record{layout: r.layout, values: values}, nil
}

func checkFieldShape(layout *types.Type, index int, value Object) *Error {
	want := layout.FieldShape(index)
	if want == nil {
		return nil
	}
	var got []int
	switch v := value.(type) {
	case *Array:
		got = []int{v.Len()}
	case *Matrix:
		r, c := v.Shape()
		got = []int{r, c}
	case *Tensor:
		got = v.Shape()
	default:
		return &Error{Kind: diagnostic.Runtime, Message: "shape requires a dense sequence"}
	}
	if !slices.EqualFunc(got, want, func(a int, b int64) bool { return int64(a) == b }) {
		return &Error{Kind: diagnostic.Runtime, Message: fmt.Sprintf("shape mismatch for %s.%s: got %v, want %v", layout.StructName(), layout.Fields()[index].Name, got, want)}
	}
	return nil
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
