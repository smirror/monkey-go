package typecheck

import "monkey-go/src/types"

func (c *checker) refBuiltin(call *builtinInvocation) *types.Type {
	if call.name == "ref" {
		return c.refConstruction(call)
	}
	cell := c.builtinArg(call, 0, nil)
	payload := c.refPayload(call, cell)
	if call.name == "read_ref" {
		return payload
	}
	value := c.builtinArg(call, 1, payload)
	if cell.Kind() == types.Never || value.Kind() == types.Never {
		return types.NeverType
	}
	return types.UnitType
}

func (c *checker) refConstruction(call *builtinInvocation) *types.Type {
	expected := typeArgument(call.expected, types.Ref, 0)
	payload := c.builtinArg(call, 0, expected)
	if payload == nil || payload.Kind() == types.Never {
		return payload
	}
	// Initializing a new cell is contextual, but an existing Ref is
	// invariant. The slot may subsequently accept any value of this type.
	if expected != nil {
		payload = expected
	}
	return construct(types.Ref, payload)
}

func (c *checker) refPayload(call *builtinInvocation, cell *types.Type) *types.Type {
	if cell.Kind() == types.Never {
		return cell
	}
	payload := typeArgument(cell, types.Ref, 0)
	if payload == nil {
		c.errorAt(call.node.Arguments[0].Span(), "%s requires Ref",call.name)
	}
	return payload
}
