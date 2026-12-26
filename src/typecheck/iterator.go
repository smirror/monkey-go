package typecheck

import "monkey-go/src/types"

// The seed fixes S. Each step yields None or Some((item, nextState)).
// Reuse callback inference for closures, named functions and generic steps.
func (c *checker) unfoldIterator(call *builtinInvocation) *types.Type {
	seed := c.builtinArg(call, 0, nil)
	if seed == nil {
		return nil
	}
	element := typeArgument(call.expected, types.Iterator, 0)
	if element == nil {
		element = types.FreshVariable()
	}
	pair := construct(types.Tuple, element, seed)
	step := c.callbackResult(call, []*types.Type{seed}, construct(types.Option, pair))
	if step == nil {
		return nil
	}
	return construct(types.Iterator, c.solver.Resolve(element))
}

func (c *checker) iteratorBuiltin(call *builtinInvocation) *types.Type {
	receiver := c.builtinArg(call, 0, nil)
	switch call.name {
	case "iter":
		return c.startIterator(call, receiver)
	case "enumerate", "zip", "flatMap":
		return c.combineIterator(call, receiver)
	}
	if receiver.Kind() == types.Stream {
		return c.streamBuiltin(call, receiver)
	}
	if call.name == "next" || call.name == "close" {
		c.errorAt(call.node.Span(), "unknown method %s on %s: requires Stream", call.name, Display(receiver))
		return nil
	}
	if receiver.Kind() != types.Iterator {
		c.errorAt(call.node.Span(), "%s requires Iterator or Stream", call.name)
		return nil
	}
	if call.name == "take" {
		c.builtinArg(call, 1, types.I64)
		return receiver
	}
	return construct(types.Array, receiver.Arguments()[0])
}

func (c *checker) combineIterator(call *builtinInvocation, receiver *types.Type) *types.Type {
	element := typeArgument(receiver, types.Iterator, 0)
	if element == nil {
		c.errorAt(call.node.Span(), "%s requires Iterator", call.name)
		return nil
	}
	switch call.name {
	case "enumerate":
		return construct(types.Iterator, construct(types.Tuple, types.I64, element))
	case "zip":
		right := typeArgument(c.builtinArg(call, 1, nil), types.Iterator, 0)
		if right == nil {
			c.errorAt(call.node.Span(), "zip requires two iterators")
			return nil
		}
		return construct(types.Iterator, construct(types.Tuple, element, right))
	default:
		return c.flatMapResult(call, element)
	}
}

func (c *checker) flatMapResult(call *builtinInvocation, element *types.Type) *types.Type {
	wanted := call.expected
	if wanted.Kind() != types.Iterator {
		wanted = nil
	}
	result := c.callbackResult(call, []*types.Type{element}, wanted)
	if result != nil && result.Kind() != types.Iterator {
		c.errorAt(call.node.Arguments[1].Span(), "flatMap callback must return Iterator")
		return nil
	}
	return result
}

func (c *checker) filterCollection(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	switch value.Kind() {
	case types.Array, types.Iterator, types.Stream:
		c.callbackResult(call, []*types.Type{value.Arguments()[0]}, types.Bool)
		return value
	default:
		c.errorAt(call.node.Span(), "filter requires Array, Iterator or Stream")
		return nil
	}
}

func (c *checker) useStream(call *builtinInvocation) *types.Type {
	receiver := c.builtinArg(call, 0, nil)
	if receiver.Kind() != types.Stream {
		c.errorAt(call.node.Span(), "use requires Stream")
		return nil
	}
	result := typeArgument(call.expected, types.Result, 0)
	if result == nil {
		result = types.FreshVariable()
	}
	wanted := construct(types.Result, result, types.Text)
	return c.callbackResult(call, []*types.Type{receiver}, wanted)
}

func (c *checker) streamBuiltin(call *builtinInvocation, receiver *types.Type) *types.Type {
	element := receiver.Arguments()[0]
	result := types.UnitType
	switch call.name {
	case "take":
		c.builtinArg(call, 1, types.I64)
		return receiver
	case "next":
		result = construct(types.Option, element)
	case "collect":
		result = construct(types.Array, element)
	}
	return construct(types.Result, result, types.Text)
}
func (c *checker) startIterator(call *builtinInvocation, receiver *types.Type) *types.Type {
	switch receiver.Kind() {
	case types.Array:
		return construct(types.Iterator, receiver.Arguments()[0])
	case types.Range:
		return construct(types.Iterator, types.I64)
	case types.String:
		return construct(types.Iterator, types.Text)
	default:
		c.errorAt(call.node.Span(), "iter requires Array, Range or String")
		return nil
	}
}
