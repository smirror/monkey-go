package verify

import (
	"fmt"
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/types"
)

// A finite source value may be subnormal or signed zero. IEEE bit-level
// constants preserve the parser/lowerer's rounding (including f32 decimal
// rounding), rather than asking SMT to reinterpret source decimal text.
func floatLiteralTerm(node ast.Expression, typ *types.Type) (term, bool) {
	literal := node
	if fitted := literalfit.Materialize(node, typ); fitted != nil {
		literal = fitted
	}
	switch n := literal.(type) {
	case *ast.FixedLiteral:
		if !types.Equal(typ, types.F32) {
			return term{}, false
		}
		return term{fmt.Sprintf("((_ to_fp 8 24) #x%08x)", math.Float32bits(n.Float)), "true", typ}, true
	case *ast.FloatLiteral:
		if !types.Equal(typ, types.F64) || math.IsNaN(n.Value) || math.IsInf(n.Value, 0) {
			return term{}, false
		}
		return term{fmt.Sprintf("((_ to_fp 11 53) #x%016x)", math.Float64bits(n.Value)), "true", typ}, true
	default:
		return term{}, false
	}
}

func finiteFloat(value string) string {
	return app("and", app("not", app("fp.isNaN", value)), app("not", app("fp.isInfinite", value)))
}

// Monkey rounds each operation to the operand's width and rejects NaN/Inf
// and division by either signed zero. IEEE equality (not SMT structural
// equality) is required because +0 and -0 compare equal in Monkey.
func (e *encoder) floatBinary(n *ast.InfixExpression, typ *types.Type, a, b term) (term, error) {
	e.usesFloat = true
	safe := app("and", a.safe, b.safe)
	switch n.Operator {
	case "==", "!=", "<", "<=", ">", ">=":
		return e.floatCompare(n, typ, a, b, safe)
	case "+", "-", "*", "/":
		if types.Equal(typ, types.F64) {
			// Only the language's existing default-width i64/f64
			// arithmetic promotion is implicit. Round the signed integer
			// exactly once to binary64, before the arithmetic operation.
			a = promoteDefaultInteger(a)
			b = promoteDefaultInteger(b)
		}
		if a.typ.Kind() != types.Float || !types.Equal(a.typ, b.typ) || !types.Equal(typ, a.typ) {
			return term{}, unsupported(n, "mixed-width floating arithmetic requires explicit conversion")
		}
		op := map[string]string{"+": "fp.add", "-": "fp.sub", "*": "fp.mul", "/": "fp.div"}[n.Operator]
		value := e.define(sortOf(typ), app(op, "RNE", a.value, b.value))
		if n.Operator == "/" {
			safe = app("and", safe, app("not", app("fp.isZero", b.value)))
		}
		return e.result(typ, value, app("and", safe, finiteFloat(value))), nil
	default:
		return term{}, unsupported(n, "floating operator "+n.Operator)
	}
}

func promoteDefaultInteger(value term) term {
	if types.Equal(value.typ, types.I64) {
		value.value = app("(_ to_fp 11 53)", "RNE", app("(_ int2bv 64)", value.value))
		value.typ = types.F64
	}
	return value
}

// Compare represented values exactly. Widen binary32 to binary64 without
// loss; never round an integer to a float for a comparison. Mixed integer
// comparisons use exact reals under the finite-value guards.
func (e *encoder) floatCompare(n *ast.InfixExpression, typ *types.Type, a, b term, safe string) (term, error) {
	if !types.Equal(typ, types.Bool) || !types.RuntimeNumeric(a.typ) || !types.RuntimeNumeric(b.typ) {
		return term{}, unsupported(n, "floating comparison requires numeric operands")
	}
	var value string
	if a.typ.Kind() == types.Float && b.typ.Kind() == types.Float {
		if !types.Equal(a.typ, b.typ) {
			if types.Equal(a.typ, types.F32) {
				a.value = app("(_ to_fp 11 53)", "RNE", a.value)
			}
			if types.Equal(b.typ, types.F32) {
				b.value = app("(_ to_fp 11 53)", "RNE", b.value)
			}
		}
		op := map[string]string{"==": "fp.eq", "!=": "fp.eq", "<": "fp.lt", "<=": "fp.leq", ">": "fp.gt", ">=": "fp.geq"}[n.Operator]
		value = app(op, a.value, b.value)
		if n.Operator == "!=" {
			value = app("not", value)
		}
	} else {
		op := n.Operator
		if op == "==" {
			op = "="
		}
		if op == "!=" {
			op = "distinct"
		}
		value = app(op, exactNumericReal(a), exactNumericReal(b))
	}
	return e.result(typ, value, safe), nil
}

func exactNumericReal(value term) string {
	if value.typ.Kind() == types.Float {
		return app("fp.to_real", value.value)
	}
	return app("to_real", value.value)
}
