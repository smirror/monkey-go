package types

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
)

// Interface is a closed, nominal method contract, not a value type.
// Signatures exclude the receiver and are invariant, including arity.
type Requirement struct {
	Name string
	Signature *Type
}

type Interface struct {
	name string
	id ID
	methods []Requirement
}

var nextInterface atomic.Uint64

func NewInterface(name string, methods []Requirement) (*Interface,error) {
	if name=="" || len(methods)==0 {
		return nil,fmt.Errorf("interface requires at least one method")
	}
	sorted:=slices.Clone(methods)
	slices.SortFunc(sorted,func(a,b Requirement)int{return strings.Compare(a.Name,b.Name)})
	for i,m:=range sorted {
		if m.Name=="" || i>0 && sorted[i-1].Name==m.Name {
			return nil,fmt.Errorf("duplicate or empty interface method %s",m.Name)
		}
		if m.Signature.Kind()!=Function || !Concrete(m.Signature) || !availableDescriptor(m.Signature) {
			return nil,fmt.Errorf("interface method %s requires a closed callable signature",m.Name)
		}
		for _,p:=range m.Signature.Parameters() {
			if p.ByName {return nil,fmt.Errorf("interface method %s requires eager parameters",m.Name)}
		}
	}
	return &Interface{name:name,id:ID(fmt.Sprintf("interface#%d:%s", nextInterface.Add(1), name)),methods:sorted},nil
}

func (i *Interface) Name() string {return i.name}
func (i *Interface) ID() ID {return i.id}
func (i *Interface) Methods() []Requirement {return slices.Clone(i.methods)}
func (i *Interface) Method(name string) (*Type,bool) {
	for _,m:=range i.methods {
		if m.Name==name {return m.Signature,true}
	}
	return nil,false
}

// Includes recognizes only the same declared contract. Structural similarity
// is not evidence of conformance.
func (i *Interface) Includes(required *Interface) bool {
	return i != nil && required != nil && i.ID() == required.ID()
}

func (t *Type) Constraint() *Interface {
	if t.Kind()!=Variable {return nil}
	return t.constraint
}
