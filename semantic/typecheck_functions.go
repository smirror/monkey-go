package semantic

import (
	"monkey-go/ast"
	"monkey-go/types"
)

func (c *checker) function(node *ast.FunctionLiteral, expected *types.Type, binding BindingID) *types.Type {
	params := make([]types.Parameter, len(node.Parameters))
	var expectedParams []types.Parameter
	var expectedResult *types.Type
	if expected.Kind() == types.Function {
		expectedParams = expected.Parameters()
		expectedResult = expected.Arguments()[0]
		if len(expectedParams) != len(params) {
			return c.error(node, "function expects %d parameters, annotation has %d", len(params), len(expectedParams))
		}
	}
	for i, param := range node.Parameters {
		typ := c.annotation(param.Annotation)
		if param.Annotation == nil && expectedParams != nil {
			typ = expectedParams[i].Type
		}
		if typ == nil && param.Annotation == nil {
			if c.genericBindings[binding] && expectedParams == nil {
				typ = types.FreshVariable()
			} else {
				c.error(param, "parameter %s requires a type annotation or callable context", param.Value)
			}
		}
		params[i] = types.Parameter{Type: typ, ByName: param.ByName}
		c.bind(param, typ)
	}
	if node.ReturnType != nil {
		expectedResult = c.annotation(node.ReturnType)
	}
	if expectedResult.Kind() == types.Variable {
		expectedResult = nil
	}
	// Recursion must have a complete signature before the body is checked.
	if binding != 0 && expectedResult != nil {
		if sig, err := types.Callable(params, expectedResult); err == nil && types.Concrete(sig) {
			c.result.BindingTypes[binding] = sig
		}
	}
	scope := &returnTypes{expected: expectedResult}
	normal := c.block(node.Body, expectedResult, scope)
	inferred := scope.join(normal)
	if expectedResult != nil {
		c.require(node.Body, normal, expectedResult)
		inferred = expectedResult
	}
	result, _ := types.Callable(params, inferred)
	return result
}

func (c *checker) call(node *ast.CallExpression, expected *types.Type, scope *returnTypes) *types.Type {
	if ident, ok := node.Function.(*ast.Identifier); ok {
		id := c.result.References[ident].Binding
		if scheme, ok := c.result.BindingSchemes[id]; ok {
			return c.genericCall(node, scheme, expected, scope)
		}
		if c.result.Bindings[id].Kind == BuiltinBinding {
			result := c.builtin(node, ident.Value, expected, scope)
			c.recordBuiltinSignature(node, result)
			return result
		}
	}
	fn := c.expression(node.Function, nil, scope)
	if fn.Kind() != types.Function {
		for _, arg := range node.Arguments {
			c.expression(arg, nil, scope)
		}
		if fn == nil || fn.Kind() == types.Never {
			return fn
		}
		return c.error(node.Function, "not a callable type: %s", types.SourceString(fn))
	}
	params := fn.Parameters()
	c.recordCallModes(node, params)
	if len(node.Arguments) != len(params) {
		return c.error(node, "expected %d arguments, got %d", len(params), len(node.Arguments))
	}
	exit := false
	for i, arg := range node.Arguments {
		param := params[i]
		argScope := scope
		if param.ByName {
			// A delayed argument has its own return boundary, like a thunk.
			argScope = &returnTypes{expected: param.Type}
		}
		actual := c.expression(arg, param.Type, argScope)
		if param.ByName {
			actual = argScope.join(actual)
		} else {
			exit = exit || actual.Kind() == types.Never
		}
		c.require(arg, actual, param.Type)
	}
	if exit {
		return types.NeverType
	}
	return fn.Arguments()[0]
}

func (c *checker) recordBuiltinSignature(node *ast.CallExpression, result *types.Type) {
	params := make([]types.Parameter, len(node.Arguments))
	c.recordCallModes(node, params)
	for i, arg := range node.Arguments {
		params[i] = types.Parameter{Type: c.result.Types[arg]}
	}
	if sig, err := types.Callable(params, result); err == nil {
		c.result.Types[node.Function] = sig
	}
}

// Keep resolved call modes separate from the resolver's candidate frames.
// The future lowering pass must still relocate eager candidate scopes.
func (c *checker) recordCallModes(node *ast.CallExpression, params []types.Parameter) {
	modes := make([]ArgumentMode, len(params))
	for i, param := range params {
		if param.ByName {
			modes[i] = ByName
		}
	}
	c.result.CallModes[node] = modes
}
