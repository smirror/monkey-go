package typecheck

import (
	"maps"
	"monkey-go/ast"
	"monkey-go/semantic"
	"monkey-go/token"
	"monkey-go/types"
	"slices"
)

// Explicit parameters are rigid in the definition and fresh flexible
// variables at each use. A recursive call within the definition sees the
// same provisional signature, not a fresh polymorphic instantiation.
func (c *checker) namedGenericFunction(node *ast.LetStatement, fn *ast.FunctionLiteral) *types.Type {
	if !c.validGenericDeclaration(node, fn) {
		return nil
	}
	outer := c.typeNames
	outerRigids := c.activeRigids
	outerBindings := maps.Clone(c.bindings)
	c.typeNames = maps.Clone(outer)
	if c.typeNames == nil {
		c.typeNames = make(map[string]*types.Type)
	}
	c.activeRigids = maps.Clone(outerRigids)
	if c.activeRigids == nil {
		c.activeRigids = make(map[types.ID]bool)
	}
	defer func() {
		c.typeNames = outer
		c.activeRigids = outerRigids
	}()
	vars := c.declareGenericParameters(fn)
	if len(vars) != len(fn.TypeParameters) {
		return nil
	}
	shape := c.shape(fn, nil)
	provisional := functionType(shape.params, shape.result)
	if provisional == nil {
		return nil
	}
	c.bind(node.Name, provisional)
	id := c.binding(node.Name)
	if c.activeGenericCalls == nil {
		c.activeGenericCalls = make(map[semantic.BindingID]scheme)
	}
	c.activeGenericCalls[id] = scheme{typ: provisional, vars: vars, explicit: true}
	typ := c.functionBody(fn, shape)
	delete(c.activeGenericCalls, id)
	c.bind(node.Name, typ)
	if typ == nil {
		return nil
	}
	if !c.noRigidEscape(fn, outerBindings, vars) || !c.usedGenericParameters(fn, vars, typ) {
		return nil
	}
	s := scheme{typ: typ, vars: vars, explicit: true}
	c.schemes[id] = s
	c.rememberScheme(id, s)
	return typ
}

func (c *checker) validGenericDeclaration(node *ast.LetStatement, fn *ast.FunctionLiteral) bool {
	if node.Mutable || node.Name.Annotation != nil {
		c.errorAt(node.Name.Span(), "explicit generic functions require an immutable let without a monomorphic binding annotation")
		return false
	}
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

func (c *checker) declareGenericParameters(fn *ast.FunctionLiteral) []types.ID {
	var vars []types.ID
	seen := make(map[string]bool)
	for _, parameter := range fn.TypeParameters {
		name := parameter.Token.Literal
		if seen[name] || primitiveTypes[name] != nil || constructors[name] != types.Invalid {
			c.errorAt(parameter.Span(), "invalid or reserved type parameter name %s", name)
			continue
		}
		seen[name] = true
		typ := c.solver.NewRigidVariable(name)
		c.typeNames[name] = typ
		c.activeRigids[typ.ID()] = true
		c.note(parameter, typ)
		vars = append(vars, typ.ID())
	}
	return vars
}

func (c *checker) usedGenericParameters(fn *ast.FunctionLiteral, vars []types.ID, typ *types.Type) bool {
	free := freeVariables(typ)
	valid := true
	for i, id := range vars {
		if !free[id] {
			c.errorAt(fn.TypeParameters[i].Span(), "type parameter %s must occur in the function signature", fn.TypeParameters[i].Token.Literal)
			valid = false
		}
	}
	return valid
}


// A flexible variable in a captured binding might otherwise unify with an
// inner rigid parameter. That is a skolem escape, not a valid generalization.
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

// Raw quantified declaration types cannot be stored or returned as ordinary
// values outside their scope. Reading a generalized binding instantiates it;
// the resulting fresh flexible variables do not violate this rule.
func (c *checker) checkRigidScope(typ *types.Type, span token.Span) {
	free := freeVariables(c.solver.Resolve(typ))
	for id := range free {
		if c.solver.IsRigid(id) && !c.activeRigids[id] {
			c.errorAt(span, "generic declaration type escapes its scope; use a specialized function value")
			return
		}
	}
}


// A declaration macro may return its final declaration's scheme metadata
// just as the ordinary let statement does. Storing that result in a binding
// or returning it from a function still goes through checkRigidScope.
func (c *checker) macroGenericDeclaration(node ast.Expression, typ *types.Type) bool {
	expansion, ok := node.(*ast.MacroExpansion)
	if !ok || expansion.Body == nil || len(expansion.Body.Statements) == 0 {
		return false
	}
	last := expansion.Body.Statements[len(expansion.Body.Statements)-1]
	if expr, ok := last.(*ast.ExpressionStatement); ok {
		return c.macroGenericDeclaration(expr.Expression, typ)
	}
	decl, ok := last.(*ast.LetStatement)
	if !ok {
		return false
	}
	fn, ok := decl.Value.(*ast.FunctionLiteral)
	if !ok || len(fn.TypeParameters) == 0 {
		return false
	}
	s, ok := c.schemes[c.binding(decl.Name)]
	return ok && types.Equal(c.solver.Resolve(s.typ), typ)
}
