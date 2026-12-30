package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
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
	inherited := 0
	if node.AssociatedType != nil {
		if family := c.genericTypes[node.AssociatedType.Token.Literal]; family != nil {
			inherited = len(family.Parameters())
		}
	}
	typ := c.checkExplicitGeneric(fn, node.Name, !node.Mutable, inherited)
	if expected != nil {
		c.require(typ, expected, node.Name.Span())
		c.bind(node.Name, expected)
		return expected
	}
	return typ
}

// Check the definition once with rigid type parameters. Only after the
// body is valid do we construct a first-class quantified callable.
func (c *checker) checkExplicitGeneric(fn *ast.FunctionLiteral, binder *ast.Identifier, remember bool, inherited int) *types.Type {
	outerBindings := maps.Clone(c.bindings)
	restore := c.enterTypeParameterScope()
	defer restore()
	vars := c.declareTypeParameters(fn.TypeParameters)
	if len(vars) != len(fn.TypeParameters) {
		return nil
	}
	ids := variableIDs(vars)
	typ := c.genericBody(fn, binder, ids)
	if typ == nil {
		return nil
	}
	// Do not publish a quantified signature with an unresolved inference
	// variable. Only the declared type parameters (including enclosing
	// rigid parameters) may remain free in an inferred signature.
	if !c.checkInferredGenericSignature(fn, typ) {
		return nil
	}
	if !c.noRigidEscape(fn, outerBindings, ids) {
		return nil
	}
	poly := c.quantifyMember(fn.TypeParameters, vars, typ, inherited)
	if poly == nil {
		return nil
	}
	c.installGeneric(binder, poly, remember)
	c.result.functionTemplates[fn] = poly
	return c.note(fn, poly)
}

func (c *checker) genericBody(fn *ast.FunctionLiteral, binder *ast.Identifier, ids []types.ID) *types.Type {
	shape := c.shape(fn, nil)
	provisional := functionType(shape.params, shape.result)
	if provisional == nil {
		return nil
	}
	id := c.beginGenericRecursion(binder, provisional, ids)
	defer delete(c.activeGenericCalls, id)
	return c.functionBody(fn, shape)
}

func (c *checker) installGeneric(binder *ast.Identifier, poly *types.Type, remember bool) {
	if binder == nil {
		return
	}
	c.bind(binder, poly)
	if remember {
		id := c.binding(binder)
		s := schemeFromQuantified(poly)
		c.schemes[id] = s
		c.rememberScheme(id, s)
	}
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

// An explicit list of type parameters is exhaustive: inference can resolve
// missing annotations to concrete or already declared rigid types, but
// cannot silently introduce another universally quantified parameter.
func (c *checker) checkInferredGenericSignature(fn *ast.FunctionLiteral, typ *types.Type) bool {
	if typ.Kind() != types.Function {
		return false
	}
	params := typ.Parameters()
	for i, param := range fn.Parameters {
		if param.Annotation == nil && !c.inferredGenericSignatureIsClosed(params[i].Type) {
			c.errorAt(param.Span(), "cannot infer generic parameter type for %s; provide a parameter annotation", param.Value)
			return false
		}
	}
	if fn.ReturnType == nil && !c.inferredGenericSignatureIsClosed(typ.Arguments()[0]) {
		c.errorAt(fn.Span(), "cannot infer generic result type; provide a result annotation")
		return false
	}
	return true
}

func (c *checker) inferredGenericSignatureIsClosed(typ *types.Type) bool {
	for id := range types.FreeVariables(c.solver.Resolve(typ)) {
		if !c.activeRigids[id] {
			return false
		}
	}
	return true
}

func (c *checker) enterTypeParameterScope() func() {
	outer, outerRigids := c.typeNames, c.activeRigids
	c.typeNames = cloneOrMake(outer)
	c.activeRigids = cloneOrMake(outerRigids)
	return func() {
		c.typeNames = outer
		c.activeRigids = outerRigids
	}
}

func (c *checker) parameterConstraint(param *ast.TypeExpression, duplicate bool) (*types.Interface, bool) {
	// A forwarding closure owns a private type scope. A caller's type of
	// the same name cannot collide with its already checked binder.
	if bound, generated := c.methodBounds[param]; generated {
		return bound.resolve(c), true
	}
	name := param.Token.Literal
	if duplicate || c.reservedParameterName(name) {
		c.errorAt(param.Span(), "invalid or reserved type parameter name %s", name)
		return nil, false
	}
	if param.Constraint == nil {
		return nil, true
	}
	constraint := c.genericConstraint(param.Constraint)
	return constraint, constraint != nil
}

func (c *checker) declareTypeParameters(parameters []*ast.TypeExpression) []*types.Type {
	var vars []*types.Type
	seen := make(map[string]bool)
	for _, parameter := range parameters {
		name := parameter.Token.Literal
		constraint, ok := c.parameterConstraint(parameter, seen[name])
		if !ok {
			continue
		}
		seen[name] = true
		var typ *types.Type
		if parameter.Form == ast.NaturalParameter {
			typ = c.solver.NewRigidNatural(name)
		} else {
			typ = c.solver.NewConstrainedRigidVariable(name, constraint)
		}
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
	return c.quantifyMember(parameters, vars, typ, 0)
}

func (c *checker) quantifyMember(parameters []*ast.TypeExpression, vars []*types.Type, typ *types.Type, inherited int) *types.Type {
	if typ == nil {
		return nil
	}
	free := types.FreeVariables(typ)
	for i, variable := range vars {
		if i >= inherited && free[variable.ID()] == nil {
			c.errorAt(parameters[i].Span(), "type parameter %s must occur in the function signature", parameters[i].Token.Literal)
			return nil
		}
	}
	poly, err := types.QuantifyMember(vars, typ, inherited)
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

func cloneOrMake[K comparable, V any](source map[K]V) map[K]V {
	if source == nil {
		return make(map[K]V)
	}
	return maps.Clone(source)
}

func reservedTypeName(name string) bool {
	return types.IsSourceTypeName(name)
}

func (c *checker) reservedParameterName(name string) bool {
	return reservedTypeName(name) || c.declaredTypes[name] != nil || c.genericTypes[name] != nil || c.interfaces[name] != nil
}
