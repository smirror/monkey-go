package types

import (
	"fmt"
	"slices"
)

// Quantify creates a first-class universally quantified callable. Its ID is
// alpha-canonical: renaming bound variables does not change type identity.
// Free variables of surrounding generic functions remain free.
func Quantify(variables []*Type, body *Type) (*Type, error) {
	return QuantifyMember(variables, body, 0)
}

// QuantifyMember permits an inherited binder to occur only in the body.
// Such a member must be selected on a concrete owner. Local function
// parameters still have to occur in the callable signature.
func QuantifyMember(variables []*Type, body *Type, inherited int) (*Type, error) {
	if inherited < 0 || inherited > len(variables) {
		return nil, fmt.Errorf("invalid inherited parameter count")
	}
	if body.Kind() != Function || len(variables) == 0 {
		return nil, fmt.Errorf("quantification requires a callable and at least one type parameter")
	}
	ownerArity, err := quantifiedOwnerArity(variables, body, inherited)
	if err != nil {
		return nil, err
	}
	t := &Type{kind: Quantified, args: []*Type{body}, bound: slices.Clone(variables), ownerArity: ownerArity}
	t.id = ID(canonicalType(t, nil, 0))
	return t, nil
}

func (t *Type) RequiresOwner() bool { return t.Kind() == Quantified && t.ownerArity != 0 }

func quantifiedOwnerArity(variables []*Type, body *Type, inherited int) (int, error) {
	free := FreeVariables(body)
	seen := make(map[ID]bool, len(variables))
	arity := 0
	for i, v := range variables {
		if v.Kind() != Variable || seen[v.ID()] {
			return 0, fmt.Errorf("invalid or unused quantified type parameter")
		}
		seen[v.ID()] = true
		if free[v.ID()] != nil {
			continue
		}
		if i >= inherited {
			return 0, fmt.Errorf("invalid or unused quantified type parameter")
		}
		arity = inherited
	}
	return arity, nil
}
