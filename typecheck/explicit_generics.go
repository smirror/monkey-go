package typecheck

import (
	"maps"
	"monkey-go/ast"
	"monkey-go/types"
)

// Explicit parameters are rigid in the definition and fresh flexible
// variables at each use. A recursive call within the definition sees the
// same provisional signature, not a fresh polymorphic instantiation.
func (c *checker) namedGenericFunction(node *ast.LetStatement, fn *ast.FunctionLiteral) *types.Type {
	if !c.validGenericDeclaration(node, fn) {
		return nil
	}
	outer := c.typeNames
	c.typeNames = maps.Clone(outer)
	if c.typeNames == nil {
		c.typeNames = make(map[string]*types.Type)
	}
	defer func() { c.typeNames = outer }()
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
	typ := c.functionBody(fn, shape)
	c.bind(node.Name, typ)
	if typ == nil {
		return nil
	}
	if !c.usedGenericParameters(fn, vars, typ) {
		return nil
	}
	id := c.binding(node.Name)
	s := scheme{typ: typ, vars: vars}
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
