package types

import (
	"fmt"
	"slices"
)

// ModuleMethod records a public nominal method's bound callable signature.
// The receiver is an exact concrete nominal application, never a local
// lexical BindingID belonging to some other source unit.
type ModuleMethod struct {
	Receiver *Type
	Name string
	Signature *Type
}

// ModuleImpl records the explicitly checked nominal conformance.
type ModuleImpl struct {
	Receiver *Type
	Contract *Interface
}

type ModuleMembers struct {
	Methods []ModuleMethod
	Impls []ModuleImpl
}

func (m ModuleMembers) clone() ModuleMembers {
	return ModuleMembers{Methods:slices.Clone(m.Methods),Impls:slices.Clone(m.Impls)}
}

func (t *Type) PublicModuleMembers() ModuleMembers {
	if !t.IsModuleNamespace() {return ModuleMembers{}}
	return t.moduleMembers.clone()
}

// ExposesNominal checks exact closed types or concrete applications of an
// exported family. Interface exports are never nominal receiver types.
func (t *Type) ExposesNominal(receiver *Type) bool {
	if !t.IsModuleNamespace() || (receiver.Kind()!=Struct && receiver.Kind()!=Enum && receiver.Kind()!=Defined) || receiver.IsModuleNamespace() {return false}
	return ExportsNominal(t.moduleTypes,receiver)
}

// OwnsExportedNominal grants entry-only extensions when the defining
// module was directly imported. A re-export alone cannot conceal an
// existing method of the original defining module.
func (t *Type) OwnsExportedNominal(receiver *Type) bool {
	if !t.IsModuleNamespace() {return false}
	for _,entry:=range t.moduleTypes {
		if entry.Owned && (Equal(entry.Closed,receiver) || entry.Generic!=nil && entry.Generic.Matches(receiver)) {return true}
	}
	return false
}

func ExportsNominal(exported map[string]ExportedType,receiver *Type) bool {
	if (receiver.Kind()!=Struct && receiver.Kind()!=Enum && receiver.Kind()!=Defined) || receiver.IsModuleNamespace() {return false}
	for _,entry:=range exported {
		if Equal(entry.Closed,receiver) || entry.Generic!=nil && entry.Generic.Matches(receiver) {return true}
	}
	return false
}

func (t *Type) validateModuleMembers(members ModuleMembers) error {
	type methodKey struct {receiver ID;name string}
	methods:=make(map[methodKey]*Type)
	for _,m:=range members.Methods {
		key:=methodKey{m.Receiver.ID(),m.Name}
		if !t.ExposesNominal(m.Receiver) || !Concrete(m.Receiver) || m.Name=="" ||
			m.Signature.Kind()!=Function || !Concrete(m.Signature) || methods[key]!=nil {
			return fmt.Errorf("invalid public method %s",m.Name)
		}
		methods[key]=m.Signature
	}
	type implKey struct {receiver,contract ID}
	seen:=make(map[implKey]bool)
	for _,impl:=range members.Impls {
		if impl.Contract==nil || !t.ExposesNominal(impl.Receiver) {return fmt.Errorf("invalid public implementation")}
		key:=implKey{impl.Receiver.ID(),impl.Contract.ID()}
		if seen[key] {return fmt.Errorf("duplicate public implementation")}
		seen[key]=true
		for _,required:=range impl.Contract.Methods() {
			if !Equal(methods[methodKey{impl.Receiver.ID(),required.Name}],required.Signature) {
				return fmt.Errorf("invalid public implementation method %s",required.Name)
			}
		}
	}
	return nil
}
