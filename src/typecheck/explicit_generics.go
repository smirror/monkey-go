package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

// Explicit parameters are rigid in the definition and fresh flexible
// variables at each use. A recursive call within the definition sees the
// same provisional signature, not a fresh polymorphic instantiation.
func (c *checker) namedGenericFunction(node *ast.LetStatement, fn *ast.FunctionLiteral) *types.Type {
	if !c.validGenericDeclaration(node, fn) {
		return nil
	}
	outerBindings := maps.Clone(c.bindings)
	restore := c.enterGenericScope()
	defer restore()
	vars := c.declareGenericParameters(fn)
	if len(vars) != len(fn.TypeParameters) {
		return nil
	}
	typ := c.checkGenericBody(node, fn, vars)
	if !c.validGenericBody(fn, outerBindings, vars, typ) {
		return nil
	}
	id := c.binding(node.Name)
	s := scheme{typ: typ, vars: vars, explicit: true}
	c.schemes[id] = s
	c.rememberScheme(id, s)
	return typ
}

func (c *checker) enterGenericScope() func() {
	outerNames, outerRigids := c.typeNames, c.activeRigids
	c.typeNames = cloneOrMake(outerNames)
	c.activeRigids = cloneOrMake(outerRigids)
	return func() {
		c.typeNames = outerNames
		c.activeRigids = outerRigids
	}
}

func cloneOrMake[K comparable, V any](source map[K]V) map[K]V {
	if source == nil {
		return make(map[K]V)
	}
	return maps.Clone(source)
}

func (c *checker) checkGenericBody(node *ast.LetStatement, fn *ast.FunctionLiteral, vars []types.ID) *types.Type {
	shape := c.shape(fn, nil)
	provisional := functionType(shape.params, shape.result)
	if provisional == nil {
		return nil
	}
	c.bind(node.Name, provisional)
	id := c.binding(node.Name)
	c.beginGenericCall(id, provisional, vars)
	defer delete(c.activeGenericCalls, id)
	typ := c.functionBody(fn, shape)
	c.bind(node.Name, typ)
	return typ
}

func (c *checker) validGenericBody(fn *ast.FunctionLiteral, outer map[semantic.BindingID]*types.Type, vars []types.ID, typ *types.Type) bool {
	if typ == nil {
		return false
	}
	if !c.noRigidEscape(fn, outer, vars) {
		return false
	}
	return c.usedGenericParameters(fn, vars, typ)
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
		if seen[name] || reservedTypeName(name) {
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

func reservedTypeName(name string) bool {
	return primitiveTypes[name] != nil || constructors[name] != types.Invalid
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
	last := lastExpansionStatement(node)
	if last == nil {
		return false
	}
	if expr, ok := last.(*ast.ExpressionStatement); ok {
		return c.macroGenericDeclaration(expr.Expression, typ)
	}
	decl, ok := last.(*ast.LetStatement)
	if !ok {
		return false
	}
	if !explicitGenericLiteral(decl.Value) {
		return false
	}
	s, ok := c.schemes[c.binding(decl.Name)]
	return ok && types.Equal(c.solver.Resolve(s.typ), typ)
}

func lastExpansionStatement(node ast.Expression) ast.Statement {
	expansion, ok := node.(*ast.MacroExpansion)
	if !ok || expansion.Body == nil {
		return nil
	}
	if n := len(expansion.Body.Statements); n != 0 {
		return expansion.Body.Statements[n-1]
	}
	return nil
}

func explicitGenericLiteral(node ast.Expression) bool {
	fn, ok := node.(*ast.FunctionLiteral)
	return ok && len(fn.TypeParameters) != 0
}

func (c *checker) beginGenericCall(id semantic.BindingID, provisional *types.Type, vars []types.ID) {
	if c.activeGenericCalls == nil {
		c.activeGenericCalls = make(map[semantic.BindingID]scheme)
	}
	c.activeGenericCalls[id] = scheme{typ: provisional, vars: vars, explicit: true}
}
