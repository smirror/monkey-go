package types

import (
	"fmt"
	"maps"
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
	t.materializeLayout()
	return slices.Clone(t.fields)
}

func (t *Type) FieldIndex(name string) (int, *Type, bool) {
	if t.Kind() == Struct {
		t.materializeLayout()
		for i, field := range t.fields {
			if field.Name == name {
				return i, field.Type, true
			}
		}
	}
	return 0, nil, false
}

const modulePrefix = "module "

// ModulePath identifies a checked namespace within its session.
func (t *Type) ModulePath() string {
	if !t.IsModuleNamespace() {
		return ""
	}
	return t.structName[len(modulePrefix):]
}

// NewModuleNamespace uses a closed record layout for heterogeneous exports.
// The name is diagnostic metadata; identity is per checked module snapshot.
func NewModuleNamespace(path string, fields []Field) (*Type,error) {
	return NewModuleNamespaceWithTypes(path,fields,nil)
}

// ExportedType identifies a closed descriptor, nominal family, transparent
// alias template or interface contract.
// It is never stored as a runtime object or an executable namespace field.
type ExportedType struct {
	Closed *Type
	Generic *Nominal
	Alias *AliasTemplate
	Contract *Interface // public constraint, never a value type
	Owned bool // nominal declaration belongs to this source unit
}

func NewModuleNamespaceWithTypes(path string,fields []Field, exported map[string]ExportedType) (*Type,error) {
	return NewModuleNamespaceWithMembers(path,fields,exported,ModuleMembers{})
}

func NewModuleNamespaceWithMembers(path string,fields []Field,exported map[string]ExportedType,members ModuleMembers) (*Type,error) {
	layout,err:=NewStruct(modulePrefix+path,fields)
	if err!=nil {return nil,err}
	for name,entry:=range exported {
		_,_,value:=layout.FieldIndex(name)
		if name == "" || value || !entry.valid() {
			return nil, fmt.Errorf("invalid or duplicate exported type %s", name)
		}
	}
	layout.moduleNamespace=true
	layout.moduleTypes=maps.Clone(exported)
	if err:=layout.validateModuleMembers(members);err!=nil {return nil,err}
	layout.moduleMembers=members.clone()
	return layout,nil
}

func (entry ExportedType) valid() bool {
	if entry.descriptorCount() != 1 {
		return false
	}
	if entry.Closed != nil {
		return Concrete(entry.Closed) && availableDescriptor(entry.Closed)
	}
	if entry.Alias != nil {
		return entry.Alias.valid()
	}
	return true
}

func (entry ExportedType) descriptorCount() int {
	count := 0
	if entry.Closed != nil { count++ }
	if entry.Generic != nil { count++ }
	if entry.Alias != nil { count++ }
	if entry.Contract != nil { count++ }
	return count
}

func (t *Type) ExportedType(name string) (ExportedType,bool) {
	if !t.IsModuleNamespace() {return ExportedType{},false}
	entry,ok:=t.moduleTypes[name]
	return entry,ok
}

func (t *Type) IsModuleNamespace() bool {
	return t.Kind()==Struct && t.moduleNamespace
}
