package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) callbackBuiltin(call *builtinInvocation) *types.Type {
	switch call.name {
	case "and_then", "or_else":
		return c.resultChain(call)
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
	value:=c.builtinArg(call,0,nil)
	kind:=value.Kind()
	if !supportsMapCollection(kind){
		c.errorAt(call.node.Arguments[0].Span(),"map requires Array, Matrix, Tensor, Iterator or Stream")
		return nil
	}
	element:=value.Arguments()[0]
	wanted:=typeArgument(call.expected,kind,0)
	result:=c.callbackResult(call,[]*types.Type{element},wanted)
	return mapCollectionResult(value,result)
}

func mapCollectionResult(receiver, element *types.Type) *types.Type {
	if rank,known:=receiver.SequenceRank(); known {
		result,_:=types.FixedTensor(element,rank)
		return result
	}
	return construct(receiver.Kind(),element)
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

func (c *checker) resultChain(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	if value.Kind() != types.Result {
		c.errorAt(call.node.Span(), "%s requires Result", call.sourceName())
		return nil
	}
	args := value.Arguments()
	index := 0
	if call.name == "or_else" {
		index = 1
	}
	mapped := c.callbackResult(call, []*types.Type{args[index]}, nil)
	if mapped.Kind() != types.Result {
		c.errorAt(call.node.Span(), "%s callback must return Result", call.sourceName())
		return nil
	}
	output := mapped.Arguments()
	inactive := 1 - index
	output[inactive] = c.join(output[inactive], args[inactive])
	return construct(types.Result, output...)
}

func (c *checker) callbackResult(call *builtinInvocation, input []*types.Type, wanted *types.Type) *types.Type {
	expr := call.node.Arguments[1]
	var fn *types.Type
	if literal, ok := expr.(*ast.FunctionLiteral); ok {
		fn = c.contextualCallback(literal, input, wanted)
	} else if conversionTarget(c.builtinName(expr))!=nil {
		// Only the resolved prelude conversion uses contextual overload
		// selection here. Preserve existing user and by-name callbacks.
		fn = c.expression(expr,callbackContext(input,wanted),call.ret)
	} else {
		fn = c.expression(expr, nil, call.ret)
	}
	call.args[1] = fn
	return c.checkCallback(call, fn, input, wanted)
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

func (c *checker) checkCallback(call *builtinInvocation, fn *types.Type, input []*types.Type, wanted *types.Type) *types.Type {
	span := call.node.Arguments[1].Span()
	if fn.Kind() == types.Quantified {
		c.result.polymorphicSources[call.node.Arguments[1]]=fn
		fn = c.instantiate(fn,span)
		call.args[1] = fn
		c.note(call.node.Arguments[1], fn)
		c.result.specializedValues[call.node.Arguments[1]]=fn
	}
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

func supportsMapCollection(kind types.Kind)bool{
	switch kind{
	case types.Array,types.Matrix,types.Tensor,types.Iterator,types.Stream:return true
	default:return false
	}
}
