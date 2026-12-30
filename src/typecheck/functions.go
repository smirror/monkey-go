package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type functionShape struct {
	params         []types.Parameter
	result         *types.Type
	explicitResult bool
}

func (c *checker) shape(node *ast.FunctionLiteral, expected *types.Type) functionShape {
	contextual, result := c.contextualSignature(node, expected)
	params := c.functionParameters(node, contextual)
	if annotation := c.annotation(node.ReturnType); annotation != nil {
		result = annotation
	}
	if result == nil {
		result = types.FreshVariable()
	}
	return functionShape{params: params, result: result, explicitResult: node.ReturnType != nil || result.Kind() != types.Variable}
}

func (c *checker) contextualSignature(node *ast.FunctionLiteral, expected *types.Type) ([]types.Parameter, *types.Type) {
	if expected.Kind() != types.Function {
		return nil, nil
	}
	params := expected.Parameters()
	if len(params) != len(node.Parameters) {
		c.errorAt(node.Span(), "function parameter count does not match annotation")
		return nil, expected.Arguments()[0]
	}
	return params, expected.Arguments()[0]
}

func (c *checker) functionParameters(node *ast.FunctionLiteral, contextual []types.Parameter) []types.Parameter {
	params := make([]types.Parameter, len(node.Parameters))
	for i, param := range node.Parameters {
		params[i] = types.Parameter{Type: c.parameterType(param, contextualParameter(contextual, i)), ByName: param.ByName}
	}
	return params
}

func contextualParameter(params []types.Parameter, index int) *types.Type {
	if index < len(params) {
		return params[index].Type
	}
	return nil
}

func (c *checker) parameterType(param *ast.Identifier, expected *types.Type) *types.Type {
	if annotation := c.annotation(param.Annotation); annotation != nil {
		return annotation
	}
	if expected != nil {
		return expected
	}
	if input := c.inferredParameter(param); input != nil {
		return input
	}
	return types.FreshVariable()
}

func (c *checker) namedFunction(node *ast.LetStatement, fn *ast.FunctionLiteral, expected *types.Type) *types.Type {
	if len(fn.TypeParameters) != 0 {
		return c.namedGenericFunction(node, fn, expected)
	}
	shape := c.shape(fn, expected)
	analysis := c.result.Analysis
	frame := analysis.Frames[analysis.Functions[fn]]
	if _, self := frame.Captures[c.binding(node.Name)]; self && !shape.explicitResult && expected == nil && !node.Mutable {
		return c.recursiveFunctions([]recursiveFunction{{decl: node, fn: fn, shape: shape}})
	}
	provisional := functionType(shape.params, shape.result)
	c.bind(node.Name, provisional) // Recursive references see this provisional signature.
	typ := c.functionBody(fn, shape)
	if expected != nil {
		c.require(typ, expected, node.Name.Span())
		typ = expected
	}
	if !node.Mutable && typ != nil {
		typ = c.generalize(fn, c.binding(node.Name), typ)
	}
	c.bind(node.Name, typ)
	c.result.functionTemplates[fn] = typ
	return c.note(fn, typ)
}

func (c *checker) function(node *ast.FunctionLiteral, expected *types.Type) *types.Type {
	if len(node.TypeParameters) != 0 {
		return c.checkExplicitGeneric(node, nil, false, 0)
	}
	typ := c.functionBody(node, c.shape(node, expected))
	c.result.functionTemplates[node] = typ
	return typ
}

func (c *checker) bodyResult(node *ast.FunctionLiteral, shape functionShape) *types.Type {
	for i, param := range node.Parameters {
		c.bind(param, shape.params[i].Type)
	}
	if node.Contract != nil {
		c.checkContract(node.Contract, shape.result)
	}
	ret := &returns{deferBody: node.DeferBody}
	if shape.explicitResult {
		ret.expected = shape.result
	}
	normal, _ := c.inFlow(c.flow, func() *types.Type {
		return c.blockExpected(node.Body, ret.expected, ret)
	})
	return c.join(append(ret.values, normal)...)
}

func (c *checker) functionBody(node *ast.FunctionLiteral, shape functionShape) *types.Type {
	// Explicit results are checked at each return and normal block tail by
	// bodyResult. Requiring their join again duplicates deferred diagnostics
	// for local functions referring to an enclosing recursive result.
	inferred := c.bodyResult(node, shape)
	if !shape.explicitResult && inferred != nil {
		if err := c.solver.Unify(shape.result, c.baseResult(shape.result, inferred)); err != nil {
			c.errorAt(node.Span(), "incompatible inferred return type")
		}
	}
	typ := c.solver.Resolve(functionType(shape.params, shape.result))
	c.checkRigidScope(typ, node.Span())
	return c.note(node, typ)
}

func (c *checker) checkContract(contract *ast.Contract, result *types.Type) {
	if contract.Requires != nil {
		c.blockExpected(contract.Requires, types.Bool, &returns{contract: true})
	}
	if contract.Ensures != nil {
		c.bind(contract.Result, result)
		c.blockExpected(contract.Ensures, types.Bool, &returns{contract: true})
	}
}

// The least solution of R = A | R is A. Nested occurrences (e.g. Array<R>)
// must still pass the solver's occurs check.
func (c *checker) baseResult(result, inferred *types.Type) *types.Type {
	result = c.solver.Resolve(result)
	if result.Kind() != types.Variable || inferred.Kind() != types.Union {
		return inferred
	}
	members := inferred.Arguments()
	for i, member := range members {
		if types.Equal(result, member) {
			return c.join(append(members[:i], members[i+1:]...)...)
		}
	}
	return inferred
}
