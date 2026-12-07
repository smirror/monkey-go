package types

import (
	"fmt"
	"slices"
	"strings"
)

// Interface is a closed, structural method contract, not a value type.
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

func NewInterface(name string, methods []Requirement) (*Interface,error) {
	if name=="" || len(methods)==0 {
		return nil,fmt.Errorf("interface requires at least one method")
	}
	sorted:=slices.Clone(methods)
	slices.SortFunc(sorted,func(a,b Requirement)int{return strings.Compare(a.Name,b.Name)})
	parts:=make([]string,len(sorted))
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
		parts[i]=fmt.Sprintf("%q:%s",m.Name,m.Signature.ID())
	}
	return &Interface{name:name,id:ID("interface{"+strings.Join(parts,";")+"}"),methods:sorted},nil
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

// Includes allows a rigid parameter with a stronger contract to satisfy a
// weaker one, without choosing a concrete implementation.
func (i *Interface) Includes(required *Interface) bool {
	if i==nil || required==nil {return false}
	for _,m:=range required.methods {
		actual,ok:=i.Method(m.Name)
		if !ok || !Equal(actual,m.Signature) {return false}
	}
	return true
}

func (t *Type) Constraint() *Interface {
	if t.Kind()!=Variable {return nil}
	return t.constraint
}
