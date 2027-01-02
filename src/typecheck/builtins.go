package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

type builtinRule struct {
	min, max int
}

var builtinArities = map[string]builtinRule{
	"type": {1, 1}, "int": {1, 1}, "float": {1, 1}, "string": {1, 1},
	"remove": {2, 2}, "merge": {2, 2},
	"format": {2, 2}, "contains": {2, 2}, "startsWith": {2, 2}, "endsWith": {2, 2},
	"split": {2, 2}, "replace": {3, 3}, "trim": {1, 1}, "upper": {1, 1}, "lower": {1, 1},
	"some": {1, 1}, "none": {0, 0}, "is_some": {1, 1}, "unwrap_or": {2, 2},
	"ok": {1, 1}, "err": {1, 1}, "is_ok": {1, 1}, "error_value": {1, 1},
	"readFile": {1, 1}, "writeFile": {2, 2}, "inputStream": {0, 0},
	"read_file": {1, 1}, "write_file": {2, 2}, "input": {0, 1},
	"get": {2, -1}, "shape": {1, 1}, "to_array": {1, 1}, "flatten": {1, 1}, "to_matrix": {1, 1}, "transpose": {1, 2}, "dense_rank": {1, 1}, "dense_size": {1, 1}, "slice_axis": {4, 4}, "broadcast_to": {2, 2}, "reshape": {2, 2}, "reverse": {1, 1}, "keys": {1, 1}, "entries": {1, 1}, "values": {1, 1},
	"range": {1, 3}, "len": {1, 1}, "first": {1, 1}, "last": {1, 1},
	"rest": {1, 1}, "push": {2, 2}, "args": {0, 0}, "print": {0, -1},
	"dense_sum": {2, 2}, "dense_min": {2, 2}, "dense_max": {2, 2},
	"dense_matmul": {2, 2}, "dense_add": {2, 2}, "dense_sub": {2, 2}, "dense_mul": {2, 2}, "dense_div": {2, 2},
	"input_stream": {0, 0}, "next": {1, 1}, "close": {1, 1}, "use": {2, 2},
	"iter": {1, 1}, "collect": {1, 1}, "take": {2, 2}, "Iterator.unfold": {2, 2},
	"fold": {3, 3}, "find": {2, 2}, "any": {2, 2}, "all": {2, 2}, "map_err": {2, 2},
	"enumerate": {1, 1}, "zip": {2, 2}, "flatMap": {2, 2},
	"sort": {1, 2}, "and_then": {2, 2}, "or_else": {2, 2},
}

var transforms = make(map[string]methods.Transform)

func init() {
	for _, m := range methods.Transforms() {
		builtinArities[m.Name] = builtinRule{m.Arity, m.Arity}
		transforms[m.Name] = m
	}
}

type builtinInvocation struct {
	name            string
	node            *ast.CallExpression
	expected        *types.Type
	ret             *returns
	args            []*types.Type
	receiverChecked bool // intrinsic method receiver is already checked once
}

func (call *builtinInvocation) sourceName() string {
	if field, ok := call.node.Function.(*ast.FieldExpression); ok {
		return field.Name.Literal
	}
	return call.name
}

func (c *checker) builtinCall(name string, node *ast.CallExpression, expected *types.Type, ret *returns) *types.Type {
	rule, ok := builtinArities[name]
	if !ok {
		c.errorAt(node.Function.Span(), "builtin %s has no static signature yet", name)
		return nil
	}
	if !c.arity(node, rule.min, rule.max) {
		return nil
	}
	call := &builtinInvocation{name: name, node: node, expected: expected, ret: ret, args: make([]*types.Type, len(node.Arguments))}
	result := c.checkBuiltin(call)
	params := make([]types.Parameter, len(call.args))
	for i, arg := range call.args {
		params[i] = types.Parameter{Type: c.solver.Resolve(arg)}
	}
	c.note(node.Function, functionType(params, result))
	c.result.CallModes[node] = make([]semantic.ArgumentMode, len(params))
	return result
}

func (c *checker) builtinArg(call *builtinInvocation, index int, expected *types.Type) *types.Type {
	if index == 0 && call.receiverChecked {
		actual := call.args[0]
		if expected != nil {
			c.require(actual, expected, call.node.Arguments[0].Span())
		}
		return actual
	}
	actual := c.expression(call.node.Arguments[index], expected, call.ret)
	call.args[index] = actual
	return actual
}

func (c *checker) checkBuiltin(call *builtinInvocation) *types.Type {
	if call.name == "format" {
		return c.formatScalar(call)
	}
	if call.name == "Iterator.unfold" {
		return c.unfoldIterator(call)
	}
	if methods.DenseNumeric(call.name) {
		return c.denseNumericBuiltin(call)
	}
	return c.checkNonNumericBuiltin(call)
}

func (c *checker) formatScalar(call *builtinInvocation) *types.Type {
	receiver := c.builtinArg(call, 0, nil)
	c.builtinArg(call, 1, types.Text)
	arg := call.node.Arguments[1]
	spec, ok := arg.(*ast.StringLiteral)
	if !ok {
		c.errorAt(arg.Span(), "format requires a string literal")
	} else if err := methods.CheckFormat(c.solver.Resolve(receiver), spec.Value); err != nil {
		c.errorAt(arg.Span(), "%s", err)
	}
	return types.Text
}

func (c *checker) checkNonNumericBuiltin(call *builtinInvocation) *types.Type {
	switch call.name {
	case "some", "none", "ok", "err", "is_some", "is_ok", "error_value", "unwrap_or":
		return c.taggedBuiltin(call)
	case "get", "first", "last", "rest", "reverse", "keys", "values", "entries", "push", "len", "remove", "merge", "contains":
		return c.collectionBuiltin(call)
	case "iter", "collect", "take", "close", "next", "enumerate", "zip", "flatMap":
		return c.iteratorBuiltin(call)
	case methods.Map, "map_err", methods.Filter, "sort", "and_then", "or_else", "fold", "find", "any", "all", "use":
		return c.callbackBuiltin(call)
	case "dense_rank", "dense_size", "slice_axis", "broadcast_to":
		return c.denseViewBuiltin(call)
	case "shape":
		return c.sequenceShapeBuiltin(call)
	case "to_array", "to_matrix", "transpose", "reshape", "flatten":
		return c.matrixBuiltin(call)
	default:
		return c.scalarBuiltin(call)
	}
}

func (c *checker) scalarBuiltin(call *builtinInvocation) *types.Type {
	switch call.name {
	case "int", "float", "string":
		return c.conversionBuiltin(call)
	case "range":
		c.allArgs(call, types.I64)
		return types.IntRange
	case "print", "type":
		c.allArgs(call, nil)
		if call.name == "type" {
			return types.Text
		}
		return types.UnitType
	case "args":
		return construct(types.Array, types.Text)
	default:
		return c.textBuiltin(call)
	}
}

func (c *checker) allArgs(call *builtinInvocation, expected *types.Type) {
	for i := range call.args {
		c.builtinArg(call, i, expected)
	}
}

func conversionTarget(name string) *types.Type {
	switch name {
	case "int":
		return types.I64
	case "float":
		return types.F64
	case "string":
		return types.Text
	default:
		return nil
	}
}

func (c *checker) conversionBuiltin(call *builtinInvocation) *types.Type {
	target := conversionTarget(call.name)
	arg := c.builtinArg(call, 0, wideLiteralHint(call.node.Arguments[0]))
	if !types.ExplicitConversion(c.solver.Resolve(arg), target) {
		c.errorAt(call.node.Span(), "cannot convert %s to %s", Display(arg), Display(target))
	}
	return target
}

func (c *checker) textBuiltin(call *builtinInvocation) *types.Type {
	c.allArgs(call, types.Text)
	switch call.name {
	case "contains", "startsWith", "endsWith":
		return types.Bool
	case "split":
		return construct(types.Array, types.Text)
	case "readFile", "read_file":
		return construct(types.Result, types.Text, types.Text)
	case "writeFile", "write_file":
		return construct(types.Result, types.I64, types.Text)
	case "inputStream", "input_stream":
		return construct(types.Stream, types.Text)
	case "input":
		return construct(types.Result, construct(types.Option, types.Text), types.Text)
	default:
		return types.Text
	}
}
