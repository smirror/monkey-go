package types

import (
	"fmt"
	"slices"
)

// ModuleMethod records a closed receiver and bound callable signature, or
// a quantified full callable template (including the receiver parameter).
// Open receiver templates cover a nominal family subject to their bounds. No lexical
// BindingID crosses the module boundary.
type ModuleMethod struct {
	Receiver  *Type
	Name      string
	Signature *Type
}

// ModuleImpl records an explicitly checked conformance.
type ModuleImpl struct {
	Receiver *Type
	Contract *Interface
}

// ModuleAssociated uses the defining family identity; the callable's
// leading quantified parameters are the inherited owner parameters.
type ModuleAssociated struct {
	Owner ID
	Name  string
	Type  *Type
}

type ModuleMembers struct {
	Methods    []ModuleMethod
	Impls      []ModuleImpl
	Associated []ModuleAssociated
}

func (m ModuleMembers) clone() ModuleMembers {
	return ModuleMembers{Methods: slices.Clone(m.Methods), Impls: slices.Clone(m.Impls), Associated: slices.Clone(m.Associated)}
}

func (t *Type) PublicModuleMembers() ModuleMembers {
	if !t.IsModuleNamespace() {
		return ModuleMembers{}
	}
	return t.moduleMembers.clone()
}

// ExposesNominal checks exact closed types or concrete applications of an
// exported family. Interface exports are never nominal receiver types.
func (t *Type) ExposesNominal(receiver *Type) bool {
	if !t.IsModuleNamespace() || (receiver.Kind() != Struct && receiver.Kind() != Enum && receiver.Kind() != Defined) || receiver.IsModuleNamespace() {
		return false
	}
	return ExportsNominal(t.moduleTypes, receiver)
}

// OwnsExportedNominal grants entry-only extensions when the defining
// module was directly imported. A re-export alone cannot conceal an
// existing method of the original defining module.
func (t *Type) OwnsExportedNominal(receiver *Type) bool {
	if !t.IsModuleNamespace() {
		return false
	}
	for _, entry := range t.moduleTypes {
		if entry.Owned && (Equal(entry.Closed, receiver) || entry.Generic != nil && entry.Generic.Matches(receiver)) {
			return true
		}
	}
	return false
}

func ExportsNominal(exported map[string]ExportedType, receiver *Type) bool {
	if (receiver.Kind() != Struct && receiver.Kind() != Enum && receiver.Kind() != Defined) || receiver.IsModuleNamespace() {
		return false
	}
	for _, entry := range exported {
		if Equal(entry.Closed, receiver) || entry.Generic != nil && entry.Generic.Matches(receiver) {
			return true
		}
	}
	return false
}

// Intrinsic implementations travel with their exported contract. They do
// not add any method or carry any executable code across modules.
func ExportsImpl(exported map[string]ExportedType, impl ModuleImpl) bool {
	if ExportsNominal(exported, impl.Receiver) {
		return true
	}
	if !ValidIntrinsicImpl(impl.Receiver, impl.Contract) {
		return false
	}
	for _, entry := range exported {
		if entry.Contract.Includes(impl.Contract) {
			return true
		}
	}
	return false
}

// ModuleBoundMethod returns the receiver-specialized contract signature.
// A method with additional method-local binders cannot satisfy a closed
// interface requirement.
func ModuleBoundMethod(m ModuleMethod, receiver *Type) *Type {
	if m.Signature.Kind() == Function {
		if Equal(m.Receiver, receiver) {
			return m.Signature
		}
		return nil
	}
	full := BindReceiverOnly(m.Signature, receiver)
	if full.Kind() != Function || len(full.params) == 0 {
		return nil
	}
	bound, _ := Callable(full.params[1:], full.args[0])
	return bound
}

// ExportsAssociatedOwner tests the public nominal identity, not its spelling.
func ExportsAssociatedOwner(exported map[string]ExportedType, id ID) bool {
	if id == "" {
		return false
	}
	for _, entry := range exported {
		if associatedExportOwner(entry) == id {
			return true
		}
	}
	return false
}

func (t *Type) validAssociated(member ModuleAssociated) bool {
	if Concrete(member.Type) {
		return ExportsAssociatedOwner(t.moduleTypes, member.Owner)
	}
	for _, entry := range t.moduleTypes {
		if associatedExportOwner(entry) != member.Owner {
			continue
		}
		family := entry.Generic
		if entry.Closed != nil {
			family = entry.Closed.nominal
		}
		if family != nil && family.allowsConstant(member.Type) {
			return true
		}
	}
	return false
}

func (n *Nominal) allowsConstant(typ *Type) bool {
	if typ.Kind() == Function || typ.Kind() == Quantified {
		return false
	}
	return availableQuantified(typ, withBoundVariables(nil, n.parameters))
}

// SpecializeConstant fixes the owner parameters of a checked constant type.
func (t *Type) SpecializeConstant(typ *Type) *Type {
	if t == nil || t.nominal == nil || !t.nominal.allowsConstant(typ) {
		return nil
	}
	sub := make(map[ID]*Type, len(t.args))
	for i, p := range t.nominal.parameters {
		sub[p.ID()] = t.args[i]
	}
	return Substitute(typ, sub)
}

func (t *Type) validateModuleMembers(members ModuleMembers) error {
	type methodKey struct {
		receiver ID
		name     string
	}
	associated := make(map[methodKey]bool)
	for _, member := range members.Associated {
		key := methodKey{member.Owner, member.Name}
		if !t.validAssociated(member) || member.Name == "" || associated[key] {
			return fmt.Errorf("invalid public associated member %s", member.Name)
		}
		associated[key] = true
	}
	methods := make(map[methodKey]ModuleMethod)
	for _, m := range members.Methods {
		key := methodKey{MethodReceiverKey(m.Receiver), m.Name}
		valid := m.Signature.Kind() == Function && Concrete(m.Receiver)
		if m.Signature.Kind() == Quantified {
			valid = Equal(MethodReceiver(m.Signature), m.Receiver)
		}
		if !t.ExposesNominal(m.Receiver) || !valid || m.Name == "" || !Concrete(m.Signature) || methods[key].Signature != nil {
			return fmt.Errorf("invalid public method %s", m.Name)
		}
		for _, old := range methods {
			if old.Name == m.Name && ReceiverTemplatesOverlap(old.Receiver, m.Receiver) {
				return fmt.Errorf("overlapping public method %s", m.Name)
			}
		}
		methods[key] = m
	}
	return t.validateModuleImpls(members)
}

func (t *Type) validateModuleImpls(members ModuleMembers) error {
	type implKey struct{ receiver, contract ID }
	seen := make(map[implKey]ModuleImpl)
	for _, impl := range members.Impls {
		if impl.Contract == nil || !ExportsImpl(t.moduleTypes, impl) {
			return fmt.Errorf("invalid public implementation")
		}
		key := implKey{MethodReceiverKey(impl.Receiver), impl.Contract.ID()}
		if seen[key].Contract != nil {
			return fmt.Errorf("duplicate public implementation")
		}
		for _, old := range seen {
			if old.Contract.ID() == impl.Contract.ID() && ReceiverTemplatesOverlap(old.Receiver, impl.Receiver) {
				return fmt.Errorf("overlapping public implementation")
			}
		}
		seen[key] = impl
		if IntrinsicReceiver(impl.Receiver) {
			continue
		}
		for _, required := range impl.Contract.Methods() {
			var method ModuleMethod
			for _, candidate := range members.Methods {
				if candidate.Name != required.Name {
					continue
				}
				if _, matches := ReceiverArguments(candidate.Receiver, impl.Receiver); matches {
					method = candidate
					break
				}
			}
			if !ReceiverConditionsCompatible(method.Receiver, impl.Receiver) || !Equal(ModuleBoundMethod(method, impl.Receiver), required.Signature) {
				return fmt.Errorf("invalid public implementation method %s", required.Name)
			}
		}
	}
	return nil
}

func associatedExportOwner(entry ExportedType) ID {
	if entry.Generic != nil {
		return entry.Generic.ID()
	}
	if entry.Closed != nil {
		return entry.Closed.NominalIdentity()
	}
	return ""
}
