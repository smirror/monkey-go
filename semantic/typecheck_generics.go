package semantic

import (
	"monkey-go/ast"
	"monkey-go/types"
)

// Initial value restriction: only direct, immutable, unannotated top-level
// function declarations may generalize. Local mutable cells and arbitrary
// function-valued expressions never introduce implicit polymorphism.
func rootGenericBindings(result *Analysis) map[BindingID]bool {
	ids := make(map[BindingID]bool)
	for _, stmt := range result.Program.Statements {
		decl, ok := stmt.(*ast.LetStatement)
		if !ok || decl.Mutable || decl.Name.Annotation != nil {
			continue
		}
		if _, ok := decl.Value.(*ast.FunctionLiteral); ok {
			ids[result.Declarations[decl.Name]] = true
		}
	}
	return ids
}

func (c *checker) finishResult(program *ast.Program) {
	typ := c.result.ResultType
	if typ == nil || types.Concrete(typ) {
		return
	}
	// A standalone generalized declaration is a scheme, not a monomorphic
	// result. Arbitrary unresolved types may not leave the submission.
	if n := len(program.Statements); n != 0 {
		if decl, ok := program.Statements[n-1].(*ast.LetStatement); ok {
			id := c.result.Declarations[decl.Name]
			if scheme, ok := c.result.BindingSchemes[id]; ok && types.Equal(typ, scheme.Body()) {
				c.result.ResultScheme = &scheme
				c.result.ResultType = nil
				return
			}
		}
	}
	c.error(program, "submission has an unresolved result type; add an annotation")
}

func (c *checker) schemeFor(node *ast.Identifier) (types.Scheme, bool) {
	id := c.result.References[node].Binding
	scheme, ok := c.result.BindingSchemes[id]
	return scheme, ok
}

func (c *checker) identifierExpected(node *ast.Identifier, expected *types.Type) *types.Type {
	scheme, ok := c.schemeFor(node)
	if !ok || expected.Kind() != types.Function || !types.Concrete(expected) {
		return c.identifier(node)
	}
	var solver types.Solver
	if err := solver.Unify(scheme.Instantiate(), expected); err != nil {
		return c.error(node, "cannot instantiate %s as %s", scheme.String(), types.SourceString(expected))
	}
	return expected
}

func resultHint(solver *types.Solver, signature, expected *types.Type) {
	result := signature.Arguments()[0]
	if !types.Concrete(result) && types.Concrete(expected) {
		// Equality fitting is an optional bidirectional hint. Unify is
		// transactional; if it fails the argument constraints still apply.
		_ = solver.Unify(result, expected)
	}
}

func (c *checker) constrainGeneric(node ast.Node, solver *types.Solver, actual, formal *types.Type) {
	if actual == nil {
		return
	}
	formal = solver.Resolve(formal)
	if types.Concrete(formal) {
		c.require(node, actual, formal)
		return
	}
	if !types.Concrete(actual) {
		c.error(node, "generic argument requires a concrete type")
		return
	}
	if err := solver.Unify(formal, actual); err != nil {
		c.error(node, "generic argument %s cannot satisfy %s", types.SourceString(actual), types.SourceString(formal))
	}
}

func (c *checker) finishInstantiation(node ast.Node, solver *types.Solver, signature *types.Type) *types.Type {
	resolved := solver.Resolve(signature)
	if !types.Concrete(resolved) {
		return c.error(node, "generic type arguments are unresolved; add a concrete type annotation")
	}
	return resolved
}

func (c *checker) genericCall(node *ast.CallExpression, scheme types.Scheme, expected *types.Type, scope *returnTypes) *types.Type {
	signature := scheme.Instantiate()
	params := signature.Parameters()
	c.recordCallModes(node, params)
	if len(node.Arguments) != len(params) {
		return c.error(node, "expected %d arguments, got %d", len(params), len(node.Arguments))
	}
	var solver types.Solver
	resultHint(&solver, signature, expected)
	exit := false
	for i, arg := range node.Arguments {
		param := params[i]
		formal := solver.Resolve(param.Type)
		var hint *types.Type
		if types.Concrete(formal) {
			hint = formal
		}
		argScope := scope
		if param.ByName {
			argScope = &returnTypes{expected: hint}
		}
		actual := c.expression(arg, hint, argScope)
		if param.ByName {
			actual = argScope.join(actual)
		} else {
			exit = exit || actual.Kind() == types.Never
		}
		c.constrainGeneric(arg, &solver, actual, formal)
	}
	resolved := c.finishInstantiation(node, &solver, signature)
	if resolved == nil {
		return nil
	}
	c.result.Types[node.Function] = resolved
	if exit {
		return types.NeverType
	}
	return resolved.Arguments()[0]
}

func (c *checker) genericCallback(node ast.Expression, scheme types.Scheme, inputs []*types.Type, expected *types.Type) *types.Type {
	signature := scheme.Instantiate()
	params := signature.Parameters()
	if len(inputs) != len(params) {
		return c.error(node, "callback expects %d parameters, got %d", len(inputs), len(params))
	}
	var solver types.Solver
	resultHint(&solver, signature, expected)
	for i, input := range inputs {
		c.constrainGeneric(node, &solver, input, params[i].Type)
	}
	resolved := c.finishInstantiation(node, &solver, signature)
	if resolved == nil {
		return nil
	}
	c.result.Types[node] = resolved
	return resolved.Arguments()[0]
}
