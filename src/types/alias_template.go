package types

import (
	"fmt"
	"slices"
)

// AliasTemplate transports a checked transparent type template across modules.
// Its binders are not nominal parameters and its target has no new identity.
type AliasTemplate struct {
	params []*Type
	target *Type
}

func NewAliasTemplate(params []*Type, target *Type) (*AliasTemplate, error) {
	a := &AliasTemplate{params: slices.Clone(params), target: target}
	if !a.valid() {
		return nil, fmt.Errorf("invalid transparent alias template")
	}
	return a, nil
}

func (a *AliasTemplate) valid() bool {
	if a == nil || len(a.params) == 0 || a.target.Kind() == Invalid {
		return false
	}
	binders, ok := aliasBinderIDs(a.params)
	if !ok {
		return false
	}
	for id := range FreeVariables(a.target) {
		if !binders[id] {
			return false
		}
	}
	return true
}

func aliasBinderIDs(params []*Type) (map[ID]bool, bool) {
	seen := make(map[ID]bool, len(params))
	for _, p := range params {
		if p.Kind() != Variable {
			return nil, false
		}
		if seen[p.ID()] {
			return nil, false
		}
		seen[p.ID()] = true
	}
	return seen, true
}

func (a *AliasTemplate) Parameters() []*Type { return slices.Clone(a.params) }
func (a *AliasTemplate) Target() *Type { return a.target }
