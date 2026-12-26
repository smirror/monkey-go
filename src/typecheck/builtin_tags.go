package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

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
			c.errorAt(call.node.Span(), "%s requires Option or None", call.sourceName())
		}
		return types.Bool
	}
	if !allAlternatives(value, func(t *types.Type) bool { return t.Kind() == types.Result }) {
		c.errorAt(call.node.Span(), "%s requires Result", call.sourceName())
		return nil
	}
	if call.name == "error_value" {
		return construct(types.Option, payloadUnion(value, 1))
	}
	return types.Bool
}

func isOption(value *types.Type) bool {
	return allAlternatives(value, func(t *types.Type) bool {
		return t.Kind() == types.Option || t.Kind() == types.None
	})
}

func allAlternatives(value *types.Type, valid func(*types.Type) bool) bool {
	if value.Kind() != types.Union {
		return valid(value)
	}
	for _, member := range value.Arguments() {
		if !allAlternatives(member, valid) {
			return false
		}
	}
	return true
}

// Callers validate the alternatives before extracting their payload types.
func payloadUnion(value *types.Type, index int) *types.Type {
	if value.Kind() == types.None {
		return types.NeverType
	}
	if value.Kind() != types.Union {
		return value.Arguments()[index]
	}
	var payloads []*types.Type
	for _, member := range value.Arguments() {
		payloads = append(payloads, payloadUnion(member, index))
	}
	result, _ := types.Join(payloads...)
	return result
}

func (c *checker) unwrapOr(call *builtinInvocation) *types.Type {
	value := c.builtinArg(call, 0, nil)
	if !allAlternatives(value, func(t *types.Type) bool {
		return t.Kind() == types.None || t.Kind() == types.Option || t.Kind() == types.Result
	}) {
		c.errorAt(call.node.Span(), "%s requires Option or Result", call.sourceName())
		return nil
	}
	payload := payloadUnion(value, 0)
	expected := call.expected
	if expected == nil && payload.Kind() == types.Array {
		if literal, ok := call.node.Arguments[1].(*ast.ArrayLiteral); ok && len(literal.Elements) == 0 {
			expected = payload
		}
	}
	return c.join(payload, c.builtinArg(call, 1, expected))
}
