package typecheck

import (
	"maps"
	"monkey-go/ast"
	"monkey-go/semantic"
	"monkey-go/token"
	"monkey-go/types"
	"slices"
)

func (c *checker) namedGenericFunction(node *ast.LetStatement, fn *ast.FunctionLiteral, expected *types.Type) *types.Type {
	if node.Mutable && expected.Kind() != types.Quantified {
		c.errorAt(node.Name.Span(), "explicit generic functions require an immutable let or an explicit quantified mutable type")
		return nil
	}
	if node.Name.Annotation != nil && expected.Kind() != types.Quantified {
		c.errorAt(node.Name.Span(), "explicit generic functions cannot have a monomorphic binding annotation")
		return nil
	}
	typ := c.checkExplicitGeneric(fn, node.Name, !node.Mutable)
	if expected != nil {
		c.require(typ, expected, node.Name.Span())
		c.bind(node.Name, expected)
		return expected
	}
	return typ
}

// Check the definition once with rigid type parameters. Only after the
// body is valid do we construct a first-class quantified callable.
func (c *checker) checkExplicitGeneric(fn *ast.FunctionLiteral, binder *ast.Identifier, remember bool) *types.Type {
	if !c.validGenericAnnotations(fn) {
		return nil
	}
	outerBindings := maps.Clone(c.bindings)
	restore := c.enterTypeParameterScope()
	defer restore()
	vars := c.declareTypeParameters(fn.TypeParameters)
	if len(vars) != len(fn.TypeParameters) {
		return nil
	}
	shape := c.shape(fn, nil)
	provisional := functionType(shape.params, shape.result)
	if provisional == nil {
		return nil
	}
	ids := variableIDs(vars)
	id := c.beginGenericRecursion(binder, provisional, ids)
	typ := c.functionBody(fn, shape)
	delete(c.activeGenericCalls, id)
	if typ == nil || !c.noRigidEscape(fn, outerBindings, ids) {
		return nil
	}
	poly := c.quantify(fn.TypeParameters, vars, typ)
	if poly == nil {
		return nil
	}
	if binder != nil {
		c.bind(binder, poly)
		if remember {
			s := scheme{typ: typ, vars: ids, explicit: true}
			c.schemes[id] = s
			c.rememberScheme(id, s)
		}
	}
	return c.note(fn, poly)
}

func (c *checker) beginGenericRecursion(binder *ast.Identifier, provisional *types.Type, vars []types.ID) semantic.BindingID {
	if binder == nil {
		return 0
	}
	c.bind(binder, provisional)
	id := c.binding(binder)
	if c.activeGenericCalls == nil {
		c.activeGenericCalls = make(map[semantic.BindingID]scheme)
	}
	c.activeGenericCalls[id] = scheme{typ: provisional, vars: vars, explicit: true}
	return id
}

func (c *checker) validGenericAnnotations(fn *ast.FunctionLiteral) bool {
	// The owner has deferred deciding annotation omission and constraint
	// inference. Retain this conservative grammar/checking boundary.
	for _, param := range fn.Parameters {
		if param.Annotation == nil {
			c.errorAt(param.Span(), "explicit generic function parameters require type annotations")
			return false
		}
	}
	if fn.ReturnType == nil {
		c.errorAt(fn.Span(), "explicit generic functions require a result annotation")
		return false
	}
	return true
}

func (c *checker) enterTypeParameterScope() func() {
	outer, outerRigids := c.typeNames, c.activeRigids
	c.typeNames = maps.Clone(outer)
	if c.typeNames == nil {
		c.typeNames = make(map[string]*types.Type)
	}
	c.activeRigids = maps.Clone(outerRigids)
	if c.activeRigids == nil {
		c.activeRigids = make(map[types.ID]bool)
	}
	return func() {
		c.typeNames = outer
		c.activeRigids = outerRigids
	}
}

func (c *checker) declareTypeParameters(parameters []*ast.TypeExpression) []*types.Type {
	var vars []*types.Type
	seen := make(map[string]bool)
	for _, parameter := range parameters {
		name := parameter.Token.Literal
		if seen[name] || primitiveTypes[name] != nil || constructors[name] != types.Invalid {
			c.errorAt(parameter.Span(), "invalid or reserved type parameter name %s", name)
			continue
		}
		seen[name] = true
		typ := c.solver.NewRigidVariable(name)
		c.typeNames[name] = typ
		c.activeRigids[typ.ID()] = true
		c.generalized[typ.ID()] = true
		c.note(parameter, typ)
		vars = append(vars, typ)
	}
	return vars
}

func variableIDs(vars []*types.Type) []types.ID {
	ids := make([]types.ID, len(vars))
	for i, variable := range vars {
		ids[i] = variable.ID()
	}
	return ids
}

func (c *checker) quantify(parameters []*ast.TypeExpression, vars []*types.Type, typ *types.Type) *types.Type {
	if typ == nil {
		return nil
	}
	free := types.FreeVariables(typ)
	for i, variable := range vars {
		if free[variable.ID()] == nil {
			c.errorAt(parameters[i].Span(), "type parameter %s must occur in the function signature", parameters[i].Token.Literal)
			return nil
		}
	}
	poly, err := types.Quantify(vars, typ)
	if err != nil {
		c.errorAt(parameters[0].Span(), "%s", err.Error())
		return nil
	}
	return poly
}

// A flexible variable in a captured binding might otherwise unify with an
// inner rigid parameter. That is a skolem escape, not valid generalization.
func (c *checker) noRigidEscape(fn *ast.FunctionLiteral, outer map[semantic.BindingID]*types.Type, vars []types.ID) bool {
	for _, id := range slices.Sorted(maps.Keys(outer)) {
		free := freeVariables(c.solver.Resolve(outer[id]))
		for _, v := range vars {
			if free[v] {
				binding := c.result.Analysis.Bindings[id]
				c.errorAt(fn.Span(), "generic type parameter escapes into enclosing binding %s; annotate the captured type", binding.Symbol.Name)
				return false
			}
		}
	}
	return true
}

// A closed quantified value may leave its scope; an unbound rigid variable
// may not. Bound variables are excluded by types.FreeVariables.
func (c *checker) checkRigidScope(typ *types.Type, span token.Span) {
	for id := range freeVariables(c.solver.Resolve(typ)) {
		if c.solver.IsRigid(id) && !c.activeRigids[id] {
			c.errorAt(span, "generic declaration type escapes its scope; use a quantified or specialized function value")
			return
		}
	}
}
