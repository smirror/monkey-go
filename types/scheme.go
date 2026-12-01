package types

import (
	"fmt"
	"strings"
)

// Scheme explicitly quantifies a callable's type variables. It is an
// immutable template, not a monomorphic type or a runtime value. Its
// internal variable identities are never printed in user-facing signatures.
type Scheme struct {
	body      *Type
	variables []*Type
}

func (s Scheme) Body() *Type { return s.body }

// QuantifyFunction accepts only variables inferable from parameters.
// Variables appearing solely in a result would be ambiguous at a call.
func QuantifyFunction(body *Type) (Scheme, error) {
	if body.Kind() != Function {
		return Scheme{}, fmt.Errorf("only function types can be generalized")
	}
	seen := make(map[ID]bool)
	var variables []*Type
	for _, param := range body.params {
		collectVariables(param.Type, seen, &variables)
	}
	count := len(variables)
	if count == 0 {
		return Scheme{}, fmt.Errorf("function has no type variables to quantify")
	}
	collectVariables(body.args[0], seen, &variables)
	if len(variables) != count {
		return Scheme{}, fmt.Errorf("result contains a type variable not inferable from parameters")
	}
	return Scheme{body: body, variables: variables}, nil
}

func collectVariables(t *Type, seen map[ID]bool, variables *[]*Type) {
	if t.Kind() == Variable {
		if !seen[t.ID()] {
			seen[t.ID()] = true
			*variables = append(*variables, t)
		}
		return
	}
	for _, param := range t.params {
		collectVariables(param.Type, seen, variables)
	}
	for _, arg := range t.args {
		collectVariables(arg, seen, variables)
	}
}

// Instantiate allocates new variables for every use. Solver state from one
// call cannot specialize the scheme or leak into a later call.
func (s Scheme) Instantiate() *Type {
	body, _ := s.InstantiateScoped()
	return body
}

// InstantiateScoped returns the fresh signature and a solver that may bind
// only its new variables. Any variables in the caller are rigid: inferring
// a callee must never silently specialize the enclosing generic function.
func (s Scheme) InstantiateScoped() (*Type, *Solver) {
	bindings := make(map[ID]*Type, len(s.variables))
	flexible := make(map[ID]bool, len(s.variables))
	for _, v := range s.variables {
		fresh := FreshVariable()
		bindings[v.ID()] = fresh
		flexible[fresh.ID()] = true
	}
	renaming := Solver{bindings: bindings}
	return renaming.Resolve(s.body), &Solver{flexible: flexible}
}

func (s Scheme) String() string {
	if s.body == nil {
		return "<invalid scheme>"
	}
	names := make(map[ID]string, len(s.variables))
	params := make([]string, len(s.variables))
	for i, v := range s.variables {
		params[i] = fmt.Sprintf("T%d", i+1)
		names[v.ID()] = params[i]
	}
	return "forall " + strings.Join(params, ", ") + ". " + sourceString(s.body, names)
}
