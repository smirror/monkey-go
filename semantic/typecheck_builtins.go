package semantic

import (
	"monkey-go/ast"
	"monkey-go/types"
)

type builtinSignature struct {
	params []*types.Type
	result *types.Type
}

var scalarBuiltins = map[string]builtinSignature{
	"split":      {[]*types.Type{types.Text, types.Text}, applyType(types.Array, types.Text)},
	"replace":    {[]*types.Type{types.Text, types.Text, types.Text}, types.Text},
	"trim":       {[]*types.Type{types.Text}, types.Text},
	"upper":      {[]*types.Type{types.Text}, types.Text},
	"lower":      {[]*types.Type{types.Text}, types.Text},
	"args":       {nil, applyType(types.Array, types.Text)},
	"read_file":  {[]*types.Type{types.Text}, applyType(types.Result, types.Text, types.Text)},
	"write_file": {[]*types.Type{types.Text, types.Text}, applyType(types.Result, types.I64, types.Text)},
}

func (c *checker) arity(node *ast.CallExpression, name string, min, max int) bool {
	n := len(node.Arguments)
	if n >= min && n <= max {
		return true
	}
	c.error(node, "%s expects %d..%d arguments, got %d", name, min, max, n)
	return false
}

func (c *checker) builtin(node *ast.CallExpression, name string, expected *types.Type, scope *returnTypes) *types.Type {
	result := c.builtinType(node, name, expected, scope)
	// Every builtin evaluates its argument expressions eagerly.
	for _, arg := range node.Arguments {
		if c.result.Types[arg].Kind() == types.Never {
			return types.NeverType
		}
	}
	return result
}

func (c *checker) builtinType(node *ast.CallExpression, name string, expected *types.Type, scope *returnTypes) *types.Type {
	if sig, ok := scalarBuiltins[name]; ok {
		if !c.arity(node, name, len(sig.params), len(sig.params)) {
			return nil
		}
		for i, arg := range node.Arguments {
			c.require(arg, c.expression(arg, sig.params[i], scope), sig.params[i])
		}
		return sig.result
	}
	switch name {
	case "range":
		return c.rangeBuiltin(node, scope)
	case "print":
		for _, arg := range node.Arguments {
			c.expression(arg, nil, scope)
		}
		return types.UnitType
	case "some", "none", "ok", "err":
		return c.constructorBuiltin(node, name, expected, scope)
	case "get":
		if !c.arity(node, name, 2, 2) {
			return nil
		}
		collection := c.expression(node.Arguments[0], nil, scope)
		payload := c.lookupPayload(collection, node.Arguments[1], scope)
		return applyType(types.Option, payload)
	case "unwrap_or":
		return c.unwrapBuiltin(node, expected, scope)
	case "push":
		return c.pushBuiltin(node, expected, scope)
	case "map", "filter", "sort":
		return c.arrayCallbackBuiltin(node, name, expected, scope)
	case "and_then", "or_else":
		return c.resultCallbackBuiltin(node, name, scope)
	case "input":
		if !c.arity(node, name, 0, 1) {
			return nil
		}
		if len(node.Arguments) == 1 {
			arg := node.Arguments[0]
			c.require(arg, c.expression(arg, types.Text, scope), types.Text)
		}
		return applyType(types.Result, applyType(types.Option, types.Text), types.Text)
	case "type", "int", "float", "string", "len", "first", "last", "rest", "reverse", "keys", "values", "is_some", "is_ok", "error_value":
		return c.unaryBuiltin(node, name, scope)
	default:
		return c.error(node, "static signature for builtin %s is not implemented", name)
	}
}

func (c *checker) rangeBuiltin(node *ast.CallExpression, scope *returnTypes) *types.Type {
	if !c.arity(node, "range", 1, 3) {
		return nil
	}
	for _, arg := range node.Arguments {
		c.require(arg, c.expression(arg, types.I64, scope), types.I64)
	}
	return types.IntRange
}

func (c *checker) constructorBuiltin(node *ast.CallExpression, name string, expected *types.Type, scope *returnTypes) *types.Type {
	if name == "none" {
		if c.arity(node, name, 0, 0) {
			return types.NoneType
		}
		return nil
	}
	if !c.arity(node, name, 1, 1) {
		return nil
	}
	kind, slot := types.Option, 0
	if name != "some" {
		kind = types.Result
		if name == "err" {
			slot = 1
		}
	}
	var payloadExpected *types.Type
	if expected.Kind() == kind {
		payloadExpected = expected.Arguments()[slot]
	}
	arg := node.Arguments[0]
	payload := c.expression(arg, payloadExpected, scope)
	if payload == nil || payload.Kind() == types.Never {
		return payload
	}
	if payloadExpected != nil {
		c.require(arg, payload, payloadExpected)
		return expected
	}
	if kind == types.Option {
		return applyType(kind, payload)
	}
	args := []*types.Type{types.NeverType, types.NeverType}
	args[slot] = payload
	return applyType(kind, args...)
}

func (c *checker) unwrapBuiltin(node *ast.CallExpression, expected *types.Type, scope *returnTypes) *types.Type {
	if !c.arity(node, "unwrap_or", 2, 2) {
		return nil
	}
	tagged := c.expression(node.Arguments[0], nil, scope)
	fallback := c.expression(node.Arguments[1], expected, scope)
	payload := successPayload(tagged)
	if tagged == nil || fallback == nil {
		return nil
	}
	if payload == nil {
		return c.error(node.Arguments[0], "unwrap_or requires Option, None or Result, got %s", types.SourceString(tagged))
	}
	return joinTypes(payload, fallback)
}

func successPayload(typ *types.Type) *types.Type {
	switch typ.Kind() {
	case types.None, types.Never:
		return types.NeverType
	case types.Option, types.Result:
		return typ.Arguments()[0]
	case types.Union:
		var values []*types.Type
		for _, member := range typ.Arguments() {
			values = append(values, successPayload(member))
		}
		return joinTypes(values...)
	default:
		return nil
	}
}

func (c *checker) pushBuiltin(node *ast.CallExpression, expected *types.Type, scope *returnTypes) *types.Type {
	if !c.arity(node, "push", 2, 2) {
		return nil
	}
	if empty, ok := node.Arguments[0].(*ast.ArrayLiteral); ok && len(empty.Elements) == 0 && expected.Kind() != types.Array {
		value := c.expression(node.Arguments[1], nil, scope)
		array := applyType(types.Array, value)
		c.result.Types[empty] = array
		return array
	}
	array := c.expression(node.Arguments[0], expected, scope)
	if array.Kind() != types.Array {
		c.expression(node.Arguments[1], nil, scope)
		if array == nil || array.Kind() == types.Never {
			return array
		}
		return c.error(node.Arguments[0], "push requires Array, got %s", types.SourceString(array))
	}
	element := array.Arguments()[0]
	value := c.expression(node.Arguments[1], element, scope)
	// push returns a fresh array; the input binding retains its original type.
	if types.Assignable(value, element) {
		return array
	}
	return applyType(types.Array, joinTypes(element, value))
}

func (c *checker) unaryBuiltin(node *ast.CallExpression, name string, scope *returnTypes) *types.Type {
	if !c.arity(node, name, 1, 1) {
		return nil
	}
	arg := node.Arguments[0]
	value := c.expression(arg, nil, scope)
	if value == nil || value.Kind() == types.Never {
		return value
	}
	switch name {
	case "type":
		return types.Text
	case "int", "float", "string":
		target := map[string]*types.Type{"int": types.I64, "float": types.F64, "string": types.Text}[name]
		if allMembers(value, func(t *types.Type) bool { return types.ExplicitConversion(t, target) }) {
			return target
		}
	case "len":
		if allMembers(value, func(t *types.Type) bool { return t.Kind() == types.Array || t.Kind() == types.String }) {
			return types.I64
		}
	case "first", "last":
		if value.Kind() == types.Array {
			return applyType(types.Option, value.Arguments()[0])
		}
	case "rest", "reverse":
		if value.Kind() == types.Array {
			return value
		}
	case "keys", "values":
		if value.Kind() == types.HashMap {
			slot := 0
			if name == "values" {
				slot = 1
			}
			return applyType(types.Array, value.Arguments()[slot])
		}
	case "is_some":
		if allMembers(value, func(t *types.Type) bool { return t.Kind() == types.Option || t.Kind() == types.None }) {
			return types.Bool
		}
	case "is_ok":
		if _, _, ok := resultPayloads(value); ok {
			return types.Bool
		}
	case "error_value":
		if _, failure, ok := resultPayloads(value); ok {
			return applyType(types.Option, failure)
		}
	}
	return c.error(arg, "%s does not accept %s", name, types.SourceString(value))
}
