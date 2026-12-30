package typecheck

import "monkey-go/src/types"

func (c *checker) collectionBuiltin(call *builtinInvocation) *types.Type {
	switch call.name {
	case "get":
		return c.collectionGet(call)
	case "contains":
		if call.args[0].Kind() != types.HashMap {
			return c.textBuiltin(call)
		}
		return c.hashMethod(call)
	case "keys", "values", "entries", "remove", "merge":
		return c.hashMethod(call)
	case "len":
		value := c.builtinArg(call, 0, nil)
		if !supportsLength(value) {
			c.errorAt(call.node.Span(), "len requires Array, String, Tuple or HashMap")
		}
		return types.I64
	case "push":
		return c.push(call)
	default:
		return c.arrayBuiltin(call)
	}
}

func (c *checker) arrayInput(call *builtinInvocation, expected *types.Type) *types.Type {
	array := c.builtinArg(call, 0, expected)
	element := typeArgument(array, types.Array, 0)
	if element == nil {
		c.errorAt(call.node.Arguments[0].Span(), "%s requires Array", call.name)
	}
	return element
}

func (c *checker) arrayBuiltin(call *builtinInvocation) *types.Type {
	element := c.arrayInput(call, nil)
	switch call.name {
	case "first", "last":
		return construct(types.Option, element)
	default:
		return construct(types.Array, element)
	}
}

func (c *checker) push(call *builtinInvocation) *types.Type {
	element := c.arrayInput(call, nil)
	wanted := typeArgument(call.expected, types.Array, 0)
	value := c.builtinArg(call, 1, wanted)
	if element == nil || value == nil {
		return nil
	}
	if element.Kind() == types.Variable {
		c.require(value, element, call.node.Span())
		element = c.solver.Resolve(element)
	}
	if wanted != nil {
		c.require(element, wanted, call.node.Span())
		return construct(types.Array, wanted)
	}
	return construct(types.Array, c.join(element, value))
}

func (c *checker) hashMethod(call *builtinInvocation) *types.Type {
	hash := c.builtinArg(call, 0, nil)
	if hash.Kind() != types.HashMap {
		c.errorAt(call.node.Span(), "%s requires HashMap", call.name)
		return nil
	}
	args := hash.Arguments()
	switch call.name {
	case "merge":
		c.builtinArg(call, 1, hash)
		return hash
	case "remove", "contains":
		key := c.builtinArg(call, 1, c.hashKeyHint(hash, call.node.Arguments[1]))
		c.require(key, args[0], call.node.Span())
		if call.name == "contains" {
			return types.Bool
		}
		return hash
	case "entries":
		return construct(types.Array, construct(types.Tuple, args...))
	case "keys":
		return construct(types.Array, args[0])
	default:
		return construct(types.Array, args[1])
	}
}

func supportsLength(value *types.Type) bool {
	switch value.Kind() {
	case types.Array, types.String, types.Tuple, types.HashMap:
		return true
	default:
		return false
	}
}

func (c *checker) collectionGet(call *builtinInvocation) *types.Type {
	collection := c.builtinArg(call, 0, nil)
	switch collection.Kind() {
	case types.Array, types.Matrix, types.Tensor:
		return c.sequenceGetType(call, collection)
	}
	if len(call.args) != 2 {
		c.errorAt(call.node.Span(), "get requires exactly one key or index")
		return nil
	}
	index := c.builtinArg(call, 1, c.hashKeyHint(collection, call.node.Arguments[1]))
	return c.positionalIndexType(collection, index, indexSite{syntax: call.node.Arguments[1], span: call.node.Span(), optional: true})
}
