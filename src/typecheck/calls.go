package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (c *checker) call(node *ast.CallExpression, expected *types.Type, ret *returns) *types.Type {
	if c.result.Analysis.TypeCalls[node] {
		return c.typeConversion(node, ret)
	}
	if index, ok := node.Function.(*ast.IndexExpression); ok {
		if c.result.Analysis.TypeApplications[index] {
			return c.explicitCall(node, index, ret)
		}
		if c.result.Analysis.MemberBrackets[index] {
			return c.memberBracketCall(node, index, ret)
		}
	}
	if field, ok := node.Function.(*ast.FieldExpression); ok {
		return c.memberCall(node, field, expected, ret)
	}
	if name := c.builtinName(node.Function); name != "" {
		if name == "import" {
			return c.staticImport(node)
		}
		return c.builtinCall(name, node, expected, ret)
	}
	if fn, ok := node.Function.(*ast.FunctionLiteral); ok {
		return c.directCall(node, fn, expected, ret)
	}
	fn := c.expression(node.Function, nil, ret)
	return c.callFunction(node, fn, ret)
}

func (c *checker) builtinName(expr ast.Expression) string {
	name, ok := expr.(*ast.Identifier)
	if !ok {
		return ""
	}
	binding := c.result.Analysis.Bindings[c.result.Analysis.References[name].Binding]
	if binding.Kind == semantic.BuiltinBinding && c.bindings[binding.ID] == nil {
		return binding.Symbol.Name
	}
	return ""
}

func (c *checker) callFunction(node *ast.CallExpression, fn *types.Type, ret *returns) *types.Type {
	fn = c.solver.Resolve(fn)
	if fn.Kind() == types.Quantified {
		c.result.polymorphicSources[node.Function] = fn
		fn = c.instantiate(fn, node.Span())
		c.note(node.Function, fn)
	}
	if fn.Kind() == types.Never {
		return c.unreachableCall(node, ret)
	}
	if fn == nil {
		return nil
	}
	if fn.Kind() != types.Function {
		c.needShape(fn)
		c.errorAt(node.Function.Span(), "cannot call %s%s", Display(fn), callHint(fn))
		return nil
	}
	params := fn.Parameters()
	if !c.arity(node, len(params), len(params)) {
		return nil
	}
	modes := make([]semantic.ArgumentMode, len(params))
	diverges := false
	for i, param := range params {
		modes[i] = parameterMode(param.ByName)
		actual := c.argument(node.Arguments[i], param.Type, modes[i], ret)
		// Still check later arguments and record the full call signature.
		if modes[i] == semantic.Eager && actual.Kind() == types.Never {
			diverges = true
		}
	}
	c.result.CallModes[node] = modes
	c.result.callSignatures[node] = fn
	if diverges {
		// Never is assignable without unification. After checking all other
		// arguments, close only still-free, call-local specializations for
		// these missing inputs. Never constrain a parameter of the caller.
		if c.returnUses != nil {
			for i, param := range params {
				input := c.solver.Resolve(param.Type)
				if modes[i] == semantic.Eager && c.nodes[node.Arguments[i]].Kind() == types.Never &&
					input.Kind() == types.Variable && c.returnUses.fresh[input.ID()] {
					if err := c.solver.Unify(input, types.NeverType); err != nil {
						c.errorAt(node.Arguments[i].Span(), "cannot infer type for non-returning argument")
					}
				}
			}
		}
		return types.NeverType
	}
	return c.solver.Resolve(fn.Arguments()[0])
}

// A non-returning callee has no parameter signature. Its arguments cannot
// affect control flow, but their internal type errors must still be checked.
func (c *checker) unreachableCall(node *ast.CallExpression, ret *returns) *types.Type {
	c.result.CallModes[node] = make([]semantic.ArgumentMode, len(node.Arguments))
	c.checkUnreachable(node.Arguments, nil, ret)
	return types.NeverType
}

func (c *checker) checkUnreachable(exprs []ast.Expression, expected *types.Type, ret *returns) {
	if len(exprs) == 0 {
		return
	}
	local := &returns{expected: ret.expected, contract: ret.contract}
	c.inFlow(c.flow, func() *types.Type {
		for _, expr := range exprs {
			if expr != nil {
				c.expression(expr, expected, local)
			}
		}
		return types.NeverType
	})
}

// A directly called literal may use the actual argument types as context.
// Arguments still resolve their names in caller scope, as recorded by #254.
func (c *checker) directCall(node *ast.CallExpression, fn *ast.FunctionLiteral, expected *types.Type, ret *returns) *types.Type {
	if len(fn.TypeParameters) != 0 {
		return c.callFunction(node, c.function(fn, nil), ret)
	}
	if !c.arity(node, len(fn.Parameters), len(fn.Parameters)) {
		return nil
	}
	params := make([]types.Parameter, len(fn.Parameters))
	modes := make([]semantic.ArgumentMode, len(params))
	for i, param := range fn.Parameters {
		annotation := c.annotation(param.Annotation)
		mode := parameterMode(param.ByName)
		actual := c.argument(node.Arguments[i], annotation, mode, ret)
		if annotation != nil {
			actual = annotation
		}
		params[i] = types.Parameter{Type: actual, ByName: param.ByName}
		modes[i] = mode
	}
	if expected == nil {
		expected = types.FreshVariable()
	}
	typ := c.function(fn, functionType(params, expected))
	c.result.CallModes[node] = modes
	return typeArgument(typ, types.Function, 0)
}

func parameterMode(byName bool) semantic.ArgumentMode {
	if byName {
		return semantic.ByName
	}
	return semantic.Eager
}

func (c *checker) argument(expr ast.Expression, expected *types.Type, mode semantic.ArgumentMode, ret *returns) *types.Type {
	if mode == semantic.Eager {
		return c.expression(expr, expected, ret)
	}
	local := &returns{expected: expected}
	normal, _ := c.inFlow(c.flow, func() *types.Type {
		return c.expression(expr, expected, local)
	})
	// The expression and each explicit return already checked their own
	// expected type. Joining them must not report the same mismatch again.
	return c.join(append(local.values, normal)...)
}

func (c *checker) arity(node *ast.CallExpression, minimum, maximum int) bool {
	count := len(node.Arguments)
	if validArity(count, minimum, maximum) {
		return true
	}
	c.errorAt(node.Span(), "wrong number of arguments: got %d, want %d..%d", count, minimum, maximum)
	return false
}

func validArity(count, minimum, maximum int) bool {
	if count < minimum {
		return false
	}
	return maximum < 0 || count <= maximum
}
