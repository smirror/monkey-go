package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) callbackBuiltin(call *builtinInvocation) *types.Type {
	switch call.name {
	case "and_then", "or_else":
		return c.chainCollection(call)
	case "fold", "find", "any", "all":
		return c.iteratorTerminal(call)
	case "map_err":
		return c.mapError(call)
	case "map":
		return c.mapCollection(call)
	case "filter":
		return c.filterCollection(call)
	case "use":
		return c.useStream(call)
	default:
		return c.arrayCallback(call)
	}
}

// Map preserves the receiver's collection kind, unlike filter and sort.
// Type-check the receiver once, then reuse the existing callback inference.
func (c *checker) mapCollection(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	kind := value.Kind()
	if !supportsMapCollection(kind) {
		c.errorAt(call.node.Arguments[0].Span(), "map requires Array, Matrix, Tensor, Iterator, Stream, Option or Result")
		return nil
	}
	if kind == types.None {
		result := c.callbackResult(call, []*types.Type{types.FreshVariable()}, typeArgument(call.expected, types.Option, 0))
		if result == nil {
			return nil
		}
		return construct(types.Option, result)
	}
	element := value.Arguments()[0]
	wanted := typeArgument(call.expected, kind, 0)
	result := c.callbackResult(call, []*types.Type{element}, wanted)
	if result == nil {
		return nil
	}
	return mapCollectionResult(value, result)
}

func (c *checker) mapError(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	if value.Kind() != types.Result {
		c.errorAt(call.node.Span(), "mapErr requires Result")
		return nil
	}
	args := value.Arguments()
	mapped := c.callbackResult(call, []*types.Type{args[1]}, typeArgument(call.expected, types.Result, 1))
	if mapped == nil {
		return nil
	}
	return construct(types.Result, args[0], mapped)
}

func mapCollectionResult(receiver, element *types.Type) *types.Type {
	if rank, known := receiver.SequenceRank(); known {
		result, _ := types.FixedTensor(element, rank)
		return result
	}
	if receiver.Kind() == types.Result {
		return construct(types.Result, element, receiver.Arguments()[1])
	}
	return construct(receiver.Kind(), element)
}

func (c *checker) arrayCallback(call *builtinInvocation) *types.Type {
	element := c.arrayInput(call, nil)
	if element == nil {
		return nil
	}
	if call.name == "sort" && len(call.args) == 1 {
		if !defaultSortable(c.solver.Resolve(element)) {
			c.errorAt(call.node.Span(), "sort requires all numbers or all strings without a comparator")
		}
		return construct(types.Array, element)
	}
	return c.arrayWithCallback(call, element)
}

func (c *checker) arrayWithCallback(call *builtinInvocation, element *types.Type) *types.Type {
	params := []*types.Type{element}
	if call.name == "sort" {
		params = append(params, element)
	}
	c.callbackResult(call, params, types.Bool)
	return construct(types.Array, element)
}

func defaultSortable(t *types.Type) bool {
	return t.Kind() == types.Never || allNumeric(t) || types.Equal(t, types.Text)
}

func allNumeric(t *types.Type) bool {
	if t.Kind() != types.Union {
		return types.RuntimeNumeric(t)
	}
	for _, member := range t.Arguments() {
		if !types.RuntimeNumeric(member) {
			return false
		}
	}
	return true
}

func (c *checker) chainCollection(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	args := value.Arguments()
	if value.Kind() == types.None {
		var mapped *types.Type
		if call.name == "and_then" {
			mapped = c.callbackResult(call, []*types.Type{types.FreshVariable()}, nil)
		} else {
			mapped = c.callbackResult(call, nil, nil)
		}
		if mapped == nil || !isOption(mapped) {
			c.errorAt(call.node.Span(), "%s callback must return Option", call.sourceName())
			return nil
		}
		return mapped
	}
	if value.Kind() == types.Option {
		if call.name == "and_then" {
			mapped := c.callbackResult(call, []*types.Type{args[0]}, nil)
			if mapped == nil || !isOption(mapped) {
				c.errorAt(call.node.Span(), "andThen callback must return Option")
				return nil
			}
			return mapped
		}
		mapped := c.callbackResult(call, nil, value)
		if mapped == nil || !isOption(mapped) {
			c.errorAt(call.node.Span(), "orElse callback must return Option")
			return nil
		}
		return value
	}
	if value.Kind() != types.Result {
		c.errorAt(call.node.Span(), "%s requires Result or Option", call.sourceName())
		return nil
	}
	index := 0
	if call.name == "or_else" {
		index = 1
	}
	mapped := c.callbackResult(call, []*types.Type{args[index]}, nil)
	if mapped == nil || mapped.Kind() != types.Result {
		c.errorAt(call.node.Span(), "%s callback must return Result", call.sourceName())
		return nil
	}
	output := mapped.Arguments()
	inactive := 1 - index
	output[inactive] = c.join(output[inactive], args[inactive])
	return construct(types.Result, output...)
}

func (c *checker) iteratorTerminal(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	if value.Kind() != types.Iterator {
		c.errorAt(call.node.Span(), "%s requires Iterator", call.sourceName())
		return nil
	}
	element := value.Arguments()[0]
	switch call.name {
	case "fold":
		initial := c.builtinArg(call, 1, nil)
		if result := c.callbackResult(call, []*types.Type{initial, element}, initial); result == nil {
			return nil
		}
		// The callback is checked against the accumulator type, but an empty
		// traversal returns the initial value unchanged. Keep that whole type
		// even when the callback happens to return a narrower subtype.
		return c.solver.Resolve(initial)
	case "find":
		c.callbackResult(call, []*types.Type{element}, types.Bool)
		return construct(types.Option, element)
	case "any", "all":
		c.callbackResult(call, []*types.Type{element}, types.Bool)
		return types.Bool
	}
	return nil
}

func (c *checker) callbackResult(call *builtinInvocation, input []*types.Type, wanted *types.Type) *types.Type {
	// The callback is last, including for fold(initial, combine).
	index := len(call.node.Arguments) - 1
	expr := call.node.Arguments[index]
	var fn *types.Type
	if literal, ok := expr.(*ast.FunctionLiteral); ok {
		fn = c.contextualCallback(literal, input, wanted)
	} else if conversionTarget(c.builtinName(expr)) != nil {
		// Only the resolved prelude conversion uses contextual overload
		// selection here. Preserve existing user and by-name callbacks.
		fn = c.expression(expr, callbackContext(input, wanted), call.ret)
	} else {
		fn = c.expression(expr, nil, call.ret)
	}
	if fn.Kind() == types.Quantified {
		c.result.polymorphicSources[expr] = fn
		fn = c.instantiate(fn, expr.Span())
		c.note(expr, fn)
		c.result.specializedValues[expr] = fn
	}
	call.args[index] = fn
	return c.checkCallback(expr, fn, input, wanted)
}

func (c *checker) contextualCallback(fn *ast.FunctionLiteral, input []*types.Type, wanted *types.Type) *types.Type {
	params := make([]types.Parameter, len(input))
	for i, typ := range input {
		params[i].Type = typ
		if i < len(fn.Parameters) {
			params[i].ByName = fn.Parameters[i].ByName
		}
	}
	if wanted == nil {
		wanted = types.FreshVariable()
	}
	return c.function(fn, functionType(params, wanted))
}

func (c *checker) checkCallback(expr ast.Expression, fn *types.Type, input []*types.Type, wanted *types.Type) *types.Type {
	span := expr.Span()
	if fn.Kind() != types.Function || len(fn.Parameters()) != len(input) {
		c.errorAt(span, "callback must be a function of arity %d", len(input))
		return nil
	}
	for i, param := range fn.Parameters() {
		c.require(input[i], param.Type, span)
	}
	result := c.solver.Resolve(fn.Arguments()[0])
	if wanted != nil {
		c.require(result, wanted, span)
	}
	return c.solver.Resolve(result)
}

func supportsMapCollection(kind types.Kind) bool {
	switch kind {
	case types.Array, types.Matrix, types.Tensor, types.Iterator, types.Stream, types.Option, types.None, types.Result:
		return true
	default:
		return false
	}
}
