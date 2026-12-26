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
	owners := make(map[string]*Interface)
	for _, contract := range contracts {
		for _, part := range contract.Components() {
			if err := addDynamicMethods(owners, part); err != nil {
				return nil, err
			}
		}
	}
	return IntersectInterfaces(contracts...)
}

func addDynamicMethods(owners map[string]*Interface, part *Interface) error {
	for _, method := range part.methods {
		if prior := owners[method.Name]; prior != nil && prior.ID() != part.ID() {
			return fmt.Errorf("conflicting dynamic method %s in %s and %s", method.Name, prior.Name(), part.Name())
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
	if len(i.components) == 0 {
		return "dyn " + i.name
	}
	names := make([]string, len(i.components))
	for j, part := range i.components {
		names[j] = part.Name()
	}
	slices.Sort(names)
	return "dyn (" + strings.Join(names, " + ") + ")"
}
