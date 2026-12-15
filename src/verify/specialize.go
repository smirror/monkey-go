package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (e *encoder) nodeType(n ast.Node) *types.Type {
	t := e.analysis.Types[n]
	if len(e.substitution) == 0 {
		return t
	}
	return types.Substitute(t, e.substitution)
}

func (e *encoder) bindingType(id semantic.BindingID) *types.Type {
	t := e.analysis.BindingTypes[id]
	if len(e.substitution) == 0 {
		return t
	}
	return types.Substitute(t, e.substitution)
}

// Instantiate only a checked, concrete direct call. Use the function body's
// binder identities, not a separately alpha-equivalent quantified signature.
func (e *encoder) applySpecialized(n *ast.CallExpression, fn function, args []term) (term, error) {
	return e.applyInstance(n, fn, e.nodeType(n.Function), args)
}

func (e *encoder) applyInstance(n *ast.CallExpression, fn function, instance *types.Type, args []term) (term, error) {
	previous := e.substitution
	defer func() { e.substitution = previous }()
	if fn.typ.Kind() != types.Quantified {
		e.substitution = nil
		return e.apply(fn, args)
	}
	poly := e.analysis.Types[fn.node]
	if poly.Kind() != types.Quantified || !types.Equal(poly, fn.typ) || instance.Kind() != types.Function || !types.Concrete(instance) {
		return term{}, unsupported(n, "generic call requires a checked concrete instantiation")
	}
	owner := types.Substitute(e.checked.AssociatedLayout(e.callField(n)), previous)
	replacements, err := types.BindMemberSpecialization(poly, instance, owner)
	if err != nil {
		return term{}, unsupported(n, err.Error())
	}
	e.substitution = replacements
	return e.apply(function{fn.node, instance}, args)
}
