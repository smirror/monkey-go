package types

import (
	"fmt"
	"slices"
)

// Quantify creates a first-class universally quantified callable. Its ID is
// alpha-canonical: renaming bound variables does not change type identity.
// Free variables of surrounding generic functions remain free.
func Quantify(variables []*Type, body *Type) (*Type, error) {
	if body.Kind() != Function || len(variables) == 0 {
		return nil, fmt.Errorf("quantification requires a callable and at least one type parameter")
	}
	free := FreeVariables(body)
	seen := make(map[ID]bool, len(variables))
	for _, variable := range variables {
		if !validQuantifier(variable, seen, free) {
			return nil, fmt.Errorf("invalid or unused quantified type parameter")
		}
		seen[variable.ID()] = true
	}
	t := &Type{kind: Quantified, args: []*Type{body}, bound: slices.Clone(variables)}
	t.id = ID(canonicalType(t, nil, 0))
	return t, nil
}


func validQuantifier(variable *Type, seen map[ID]bool, free map[ID]*Type) bool {
	return variable.Kind() == Variable && !seen[variable.ID()] && free[variable.ID()] != nil
}
