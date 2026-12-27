package types

import (
	"fmt"
	"slices"
	"strings"
)

// A dynamic method name must select one declaring interface, even when
// distinct components have identical signatures. Generic bounds are less
// restrictive and continue to share compatible requirements.
func IntersectDynamicInterfaces(contracts ...*Interface) (*Interface, error) {
	return intersectDisjoint("dynamic", contracts...)
}

func intersectDisjoint(kind string, contracts ...*Interface) (*Interface, error) {
	owners := make(map[string]*Interface)
	for _, contract := range contracts {
		for _, part := range contract.Components() {
			if err := addDisjointMethods(kind, owners, part); err != nil {
				return nil, err
			}
		}
	}
	return IntersectInterfaces(contracts...)
}

func addDisjointMethods(kind string, owners map[string]*Interface, part *Interface) error {
	for _, method := range part.methods {
		if prior := owners[method.Name]; prior != nil && prior.ID() != part.ID() {
			return fmt.Errorf("conflicting %s method %s in %s and %s", kind, method.Name, prior.Name(), part.Name())
		}
		owners[method.Name] = part
	}
	return nil
}

// DynamicInterface is an explicit, closed existential. It retains the
// nominal identity of every component, not just the combined method set.
func DynamicInterface(contract *Interface) *Type {
	if contract == nil {
		return nil
	}
	return &Type{kind: Dynamic, id: ID("dyn<" + string(contract.ID()) + ">"), constraint: contract}
}

func (t *Type) DynamicContract() *Interface {
	if t.Kind() != Dynamic {
		return nil
	}
	return t.constraint
}

// DynamicName is stable even when declaration IDs are allocated in a
// different order (for example, in another editor or REPL session).
func (i *Interface) DynamicName() string {
	if i.name != "" {
		return "dyn " + i.name
	}
	names := i.componentNames()
	slices.Sort(names)
	return "dyn (" + strings.Join(names, " + ") + ")"
}
