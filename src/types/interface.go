package types

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
)

// Requirement signatures exclude the receiver and are invariant, including arity.
type Requirement struct {
	Name      string
	Signature *Type
}

// Interface is a nominal method contract or a conjunction of contracts.
type Interface struct {
	name       string // empty only for anonymous intersections
	id         ID
	methods    []Requirement
	components []*Interface // original nominal contracts of an intersection
}

var nextInterface atomic.Uint64

func NewInterface(name string, methods []Requirement) (*Interface, error) {
	if name == "" || len(methods) == 0 {
		return nil, fmt.Errorf("interface requires at least one method")
	}
	sorted := slices.Clone(methods)
	slices.SortFunc(sorted, func(a, b Requirement) int { return strings.Compare(a.Name, b.Name) })
	for i, m := range sorted {
		if m.Name == "" || i > 0 && sorted[i-1].Name == m.Name {
			return nil, fmt.Errorf("duplicate or empty interface method %s", m.Name)
		}
		if m.Signature.Kind() != Function || !Concrete(m.Signature) || !availableDescriptor(m.Signature) {
			return nil, fmt.Errorf("interface method %s requires a closed callable signature", m.Name)
		}
		for _, p := range m.Signature.Parameters() {
			if p.ByName {
				return nil, fmt.Errorf("interface method %s requires eager parameters", m.Name)
			}
		}
	}
	return &Interface{name: name, id: ID(fmt.Sprintf("interface#%d:%s", nextInterface.Add(1), name)), methods: sorted}, nil
}

func (i *Interface) Name() string {
	if i.name != "" {
		return i.name
	}
	return strings.Join(i.componentNames(), " + ")
}

func (i *Interface) componentNames() []string {
	names := make([]string, len(i.components))
	for j, part := range i.components {
		names[j] = part.Name()
	}
	return names
}
func (i *Interface) ID() ID                 { return i.id }
func (i *Interface) Methods() []Requirement { return slices.Clone(i.methods) }
func (i *Interface) Method(name string) (*Type, bool) {
	for _, m := range i.methods {
		if m.Name == name {
			return m.Signature, true
		}
	}
	return nil, false
}

// Includes is nominal set inclusion, never structural method matching.
func (i *Interface) Includes(required *Interface) bool {
	if i == nil || required == nil {
		return false
	}
	for _, want := range required.Components() {
		if !slices.ContainsFunc(i.Components(), func(have *Interface) bool { return have.ID() == want.ID() }) {
			return false
		}
	}
	return true
}

// Components returns the original nominal requirements of a bound.
func (i *Interface) Components() []*Interface {
	if i == nil {
		return nil
	}
	if len(i.components) == 0 {
		return []*Interface{i}
	}
	return slices.Clone(i.components)
}

func (t *Type) Constraint() *Interface {
	if t.Kind() != Variable {
		return nil
	}
	return t.constraint
}
