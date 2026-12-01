package typecheck

import (
	"monkey-go/ast"
	"monkey-go/types"
)

type functionShape struct {
	params []types.Parameter
	result *types.Type
	explicitResult bool
}

func (c *checker) shape(node *ast.FunctionLiteral, expected *types.Type) functionShape {
	var contextual []types.Parameter
	var result *types.Type
	if expected.Kind() == types.Function {
		contextual = expected.Parameters()
		result = expected.Arguments()[0]
		if len(contextual) != len(node.Parameters) {
			c.errorAt(node.Span(), "function parameter count does not match annotation")
			contextual = nil
		}
	}
	params := make([]types.Parameter, len(node.Parameters))
	for i, param := range node.Parameters {
		var context *types.Type
		if i < len(contextual) {
			context = contextual[i].Type
		}
		params[i] = types.Parameter{Type: c.parameterType(param, context), ByName: param.ByName}
	}
	if annotation := c.annotation(node.ReturnType); annotation != nil {
		result = annotation
	}
	explicit := result != nil && result.Kind() != types.Variable
	if result == nil {
		result = types.FreshVariable()
	}
	return functionShape{params: params, result: result, explicitResult: explicit}
}

func (c *checker) parameterType(param *ast.Identifier, expected *types.Type) *types.Type {
	if annotation := c.annotation(param.Annotation); annotation != nil {
		return annotation
	}
	if expected != nil {
		return expected
	}
	return types.FreshVariable()
}

func (c *checker) namedFunction(node *ast.LetStatement, fn *ast.FunctionLiteral, expected *types.Type) *types.Type {
	shape := c.shape(fn, expected)
	provisional := functionType(shape.params, shape.result)
	c.bind(node.Name, provisional) // Recursive references see this provisional signature.
	typ := c.functionBody(fn, shape)
	if expected != nil {
		c.require(typ, expected, node.Name.Span())
		typ = expected
	}
	c.bind(node.Name, typ)
	if !node.Mutable && typ != nil {
		c.generalize(fn, c.binding(node.Name), typ)
	}
	return typ
}

func (c *checker) function(node *ast.FunctionLiteral, expected *types.Type) *types.Type {
	return c.functionBody(node, c.shape(node, expected))
}

func (c *checker) functionBody(node *ast.FunctionLiteral, shape functionShape) *types.Type {
	for i, param := range node.Parameters {
		c.bind(param, shape.params[i].Type)
	}
	ret := &returns{}
	if shape.explicitResult {
		ret.expected = shape.result
	}
	normal := c.blockExpected(node.Body, ret.expected, ret)
	inferred := c.join(append(ret.values, normal)...)
	if shape.explicitResult {
		c.require(inferred, shape.result, node.Body.Span())
	} else if inferred != nil {
		if err := c.solver.Unify(shape.result, inferred); err != nil {
			c.errorAt(node.Span(), "incompatible inferred return type")
		}
	}
	typ := c.solver.Resolve(functionType(shape.params, shape.result))
	return c.note(node, typ)
}
