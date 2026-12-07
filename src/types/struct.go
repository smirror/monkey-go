package types

import (
	"fmt"
	"slices"
	"sync/atomic"
)

type Field struct {
	Name string
	Type *Type
}

var nextStruct atomic.Uint64

// NewStruct creates a distinct nominal identity, even for an identical
// name and layout. Fields are closed descriptors; recursive and generic
// structs are intentionally not represented by this initial constructor.
func NewStruct(name string, fields []Field) (*Type, error) {
	if name == "" {
		return nil, fmt.Errorf("missing struct name")
	}
	if err := validateStructFields(fields); err != nil {
		return nil, err
	}
	id := ID(fmt.Sprintf("struct#%d:%s", nextStruct.Add(1), name))
	return &Type{kind: Struct, id: id, structName: name, fields: slices.Clone(fields)}, nil
}

func validateStructFields(fields []Field) error {
	seen := make(map[string]bool)
	for _, field := range fields {
		if field.Name == "" || seen[field.Name] {
			return fmt.Errorf("duplicate or empty struct field %s", field.Name)
		}
		if !Concrete(field.Type) || !availableDescriptor(field.Type) {
			return fmt.Errorf("field %s must have a closed supported type", field.Name)
		}
		seen[field.Name] = true
	}
	return nil
}

func (t *Type) StructName() string {
	if t.Kind() != Struct {
		return ""
	}
	return t.structName
}

func (t *Type) Fields() []Field {
	if t.Kind() != Struct {
		return nil
	}
	return slices.Clone(t.fields)
}

func (t *Type) FieldIndex(name string) (int, *Type, bool) {
	if t.Kind() == Struct {
		for i, field := range t.fields {
			if field.Name == name {
				return i, field.Type, true
			}
		}
	}
	return 0, nil, false
}

// NewModuleNamespace uses a closed record layout for heterogeneous exports.
// The name is diagnostic metadata; identity is per checked module snapshot.
func NewModuleNamespace(path string, fields []Field) (*Type,error) {
	layout,err:=NewStruct("module "+path,fields)
	if err!=nil {return nil,err}
	layout.moduleNamespace=true
	return layout,nil
}

func (t *Type) IsModuleNamespace() bool {
	return t.Kind()==Struct && t.moduleNamespace
}
