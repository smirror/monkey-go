package typecheck

import "monkey-go/types"

func (c *checker) taggedBuiltin(call *builtinInvocation) *types.Type {
	switch call.name {
	case "none":
		return types.NoneType
	case "some":
		wanted := typeArgument(call.expected, types.Option, 0)
		return construct(types.Option, c.builtinArg(call, 0, wanted))
	case "ok", "err":
		return c.resultConstructor(call)
	case "is_some", "is_ok", "error_value":
		return c.taggedPredicate(call)
	default:
		return c.unwrapOr(call)
	}
}

func (c *checker) resultConstructor(call *builtinInvocation) *types.Type {
	index := 0
	if call.name == "err" {
		index = 1
	}
	wanted := typeArgument(call.expected, types.Result, index)
	value := c.builtinArg(call, 0, wanted)
	args := []*types.Type{types.NeverType, types.NeverType}
	args[index] = value
	return construct(types.Result, args...)
}

func (c *checker) taggedPredicate(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	if call.name == "is_some" {
		if !isOption(value) {
			c.errorAt(call.node.Span(), "is_some requires Option or None")
		}
		return types.Bool
	}
	if value.Kind() != types.Result {
		c.errorAt(call.node.Span(), "%s requires Result", call.name)
		return nil
	}
	if call.name == "error_value" {
		return construct(types.Option, value.Arguments()[1])
	}
	return types.Bool
}

func isOption(value *types.Type) bool {
	return value.Kind() == types.Option || value.Kind() == types.None
}

func (c *checker) unwrapOr(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	fallback := c.builtinArg(call, 1, call.expected)
	switch value.Kind() {
	case types.None:
		return fallback
	case types.Option, types.Result:
		return c.join(value.Arguments()[0], fallback)
	default:
		c.errorAt(call.node.Span(), "unwrap_or requires Option or Result")
		return nil
	}
}
