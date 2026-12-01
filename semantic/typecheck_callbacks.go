package semantic

import (
	"monkey-go/ast"
	"monkey-go/types"
)

// Callback builtins pass already evaluated values, even to lazy parameters.
// The callback's declared parameter modes remain part of its ordinary type.
func (c *checker) callback(node ast.Expression, inputs []*types.Type, resultHint *types.Type, scope *returnTypes) *types.Type {
	if ident, ok := node.(*ast.Identifier); ok {
		if scheme, ok := c.schemeFor(ident); ok {
			return c.genericCallback(node, scheme, inputs, resultHint)
		}
	}
	if resultHint == nil {
		resultHint = types.FreshVariable()
	}
	params := make([]types.Parameter, len(inputs))
	for i, input := range inputs {
		params[i] = types.Parameter{Type: input}
	}
	context, _ := types.Callable(params, resultHint)
	fn := c.expression(node, context, scope)
	if fn == nil || fn.Kind() == types.Never {
		return fn
	}
	if fn.Kind() != types.Function {
		return c.error(node, "callback must be a function, got %s", types.SourceString(fn))
	}
	actual := fn.Parameters()
	if len(actual) != len(inputs) {
		return c.error(node, "callback expects %d parameters, got %d", len(inputs), len(actual))
	}
	for i, input := range inputs {
		c.require(node, input, actual[i].Type)
	}
	return fn.Arguments()[0]
}

func (c *checker) arrayCallbackBuiltin(node *ast.CallExpression, name string, expected *types.Type, scope *returnTypes) *types.Type {
	min := 2
	if name == "sort" {
		min = 1
	}
	if !c.arity(node, name, min, 2) {
		return nil
	}
	var arrayHint *types.Type
	if name != "map" {
		arrayHint = expected
	}
	array := c.expression(node.Arguments[0], arrayHint, scope)
	if array == nil || array.Kind() == types.Never {
		return array
	}
	if array.Kind() != types.Array {
		return c.error(node.Arguments[0], "%s requires Array, got %s", name, types.SourceString(array))
	}
	element := array.Arguments()[0]
	if name == "sort" && len(node.Arguments) == 1 {
		if !defaultSortable(element) {
			return c.error(node.Arguments[0], "sort without a comparator requires all numbers or all Strings")
		}
		return array
	}
	inputs := []*types.Type{element}
	if name == "sort" {
		inputs = append(inputs, element)
	}
	var hint *types.Type
	if name != "map" {
		hint = types.Bool
	} else if expected.Kind() == types.Array {
		hint = expected.Arguments()[0]
	}
	result := c.callback(node.Arguments[1], inputs, hint, scope)
	if result == nil {
		return nil
	}
	if name == "map" {
		return applyType(types.Array, result)
	}
	c.require(node.Arguments[1], result, types.Bool)
	return array
}

func defaultSortable(element *types.Type) bool {
	if types.Equal(element, types.Text) {
		return true
	}
	return allMembers(element, func(member *types.Type) bool {
		return types.RuntimeNumeric(member) || member.Kind() == types.Never
	})
}

// Only tagged Result alternatives are accepted. Their payload types may be
// joined independently because a success never exposes the error payload,
// and an error never exposes the success payload.
func resultPayloads(typ *types.Type) (success, failure *types.Type, ok bool) {
	switch typ.Kind() {
	case types.Result:
		args := typ.Arguments()
		return args[0], args[1], true
	case types.Union:
		var successes, failures []*types.Type
		for _, member := range typ.Arguments() {
			s, f, valid := resultPayloads(member)
			if !valid {
				return nil, nil, false
			}
			successes, failures = append(successes, s), append(failures, f)
		}
		return joinTypes(successes...), joinTypes(failures...), true
	default:
		return nil, nil, false
	}
}

func (c *checker) resultCallbackBuiltin(node *ast.CallExpression, name string, scope *returnTypes) *types.Type {
	if !c.arity(node, name, 2, 2) {
		return nil
	}
	original := c.expression(node.Arguments[0], nil, scope)
	if original == nil || original.Kind() == types.Never {
		return original
	}
	success, failure, ok := resultPayloads(original)
	if !ok {
		return c.error(node.Arguments[0], "%s requires Result", name)
	}
	input := success
	if name == "or_else" {
		input = failure
	}
	callback := c.callback(node.Arguments[1], []*types.Type{input}, nil, scope)
	if callback == nil {
		return nil
	}
	if callback.Kind() == types.Never {
		// Only the inactive branch can produce a normal result.
		if name == "and_then" {
			return applyType(types.Result, types.NeverType, failure)
		}
		return applyType(types.Result, success, types.NeverType)
	}
	s, f, ok := resultPayloads(callback)
	if !ok {
		return c.error(node.Arguments[1], "%s callback must return Result", name)
	}
	if input.Kind() == types.Never {
		return original
	}
	if name == "and_then" {
		return applyType(types.Result, s, joinTypes(failure, f))
	}
	return applyType(types.Result, joinTypes(success, s), f)
}
