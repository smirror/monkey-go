package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Explicit conversions must preserve the interpreter's checked widths and
// IEEE rounding. String parsing and unsupported overloads fail closed.
func (e *encoder) numericConversion(n *ast.CallExpression, t *types.Type, env bindings) (term, error) {
	if len(n.Arguments) != 1 || !types.RuntimeNumeric(t) {
		return term{}, unsupported(n, "unsupported numeric conversion")
	}
	v, err := e.expression(n.Arguments[0], env)
	if err != nil {
		return term{}, err
	}
	return e.numericValue(n, t, v)
}

func (e *encoder) numericValue(n ast.Node, t *types.Type, v term) (term, error) {
	if !types.RuntimeNumeric(v.typ) && !types.Equal(v.typ, types.Bool) {
		return term{}, unsupported(n, "conversion requires numeric or boolean input")
	}
	value, safe := v.value, v.safe
	if v.typ.Kind() == types.Float {
		safe = all(safe, finiteFloat(value))
		e.usesFloat = true
	}
	if types.Equal(v.typ, types.Bool) {
		value = app("ite", value, "1", "0")
	}
	if t.Kind() == types.Integer {
		if v.typ.Kind() == types.Float {
			real := e.define("Real", app("fp.to_real", value))
			value = app("ite", app("<", real, "0"), app("-", app("to_int", app("-", real))), app("to_int", real))
		}
		value = e.define("Int", value)
		return e.result(t, value, all(safe, inRange(value, t))), nil
	}
	return e.toFloat(n, t, term{value, safe, v.typ})
}

func (e *encoder) toFloat(n ast.Node, t *types.Type, v term) (term, error) {
	value, safe := v.value, v.safe
	e.usesFloat = true
	eb, sb := 11, 53
	if types.Equal(t, types.F32) {
		eb, sb = 8, 24
	}
	op := fmt.Sprintf("(_ to_fp %d %d)", eb, sb)
	switch v.typ.Kind() {
	case types.Float:
		if !types.Equal(v.typ, t) {
			value = app(op, "RNE", value)
		}
	case types.Integer:
		if !v.typ.Signed() {
			op = fmt.Sprintf("(_ to_fp_unsigned %d %d)", eb, sb)
		}
		value = app(op, "RNE", app(fmt.Sprintf("(_ int2bv %d)", v.typ.NumericWidth()), value))
	case types.Boolean:
		value = app(op, "RNE", app("(_ int2bv 8)", value))
	default:
		return term{}, unsupported(n, "unsupported conversion input")
	}
	value = e.define(sortOf(t), value)
	return e.result(t, value, all(safe, finiteFloat(value))), nil
}
