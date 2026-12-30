package verify

import (
	"math"
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/types"
	"strconv"
)

func definedScalar(t *types.Type) bool {
	if t.Kind() != types.Defined {
		return false
	}
	base := types.ScalarBase(t)
	return base.Kind() == types.Integer || base.Kind() == types.Boolean || base.Kind() == types.Float
}

func definedLiteral(node ast.Expression, t *types.Type) (term, bool) {
	base := types.ScalarBase(t)
	if base.Kind() == types.Integer {
		if v, ok := literalfit.IntegerValue(node); ok && types.IntegerFitsBig(base, v) {
			return term{numeral(v), "true", t}, true
		}
	}
	if base.Kind() == types.Float {
		if v, ok := floatLiteralTerm(node, base); ok {
			v.typ = t
			return v, true
		}
		if types.Equal(base, types.F64) {
			if n, ok := literalfit.IntegerValue(node); ok {
				v, accuracy := new(big.Float).SetInt(n).Float64()
				if accuracy != big.Exact || math.IsInf(v, 0) {
					return term{}, false
				}
				if p, ok := node.(*ast.PrefixExpression); ok && p.Operator == "-" && n.Sign() == 0 {
					v = math.Copysign(0, -1)
				}
				literal := &ast.FloatLiteral{Value: v}
				out, ok := floatLiteralTerm(literal, base)
				out.typ = t
				return out, ok
			}
			if p, ok := node.(*ast.PrefixExpression); ok && p.Operator == "-" {
				if f, ok := p.Right.(*ast.FloatLiteral); ok {
					out, ok := floatLiteralTerm(&ast.FloatLiteral{Value: -f.Value}, base)
					out.typ = t
					return out, ok
				}
			}
		}
	}
	if b, ok := node.(*ast.Boolean); ok && base.Kind() == types.Boolean {
		return term{strconv.FormatBool(b.Value), "true", t}, true
	}
	return term{}, false
}

// Defined values reuse the payload sort, but never the payload's source
// identity. Each explicit conversion changes one checked nominal layer;
// wrapping a union/Option may require the existing widening encoding.
func (e *encoder) definedConversion(n *ast.CallExpression, target *types.Type, env bindings) (term, error) {
	if len(n.Arguments) != 1 {
		return term{}, unsupported(n, "defined conversion arity")
	}
	v, err := e.expression(n.Arguments[0], env)
	if err != nil {
		return term{}, err
	}
	if v.typ.Kind() != types.Defined && target.Kind() != types.Defined {
		return term{}, unsupported(n, "unsupported defined conversion")
	}
	if types.Equal(v.typ, target) || types.Equal(v.typ.DefinedBase(), target) {
		return e.result(target, v.value, v.safe), nil
	}
	if target.Kind() == types.Defined {
		base := target.DefinedBase()
		if types.Assignable(v.typ, base) {
			w, err := e.widen(n, v, base)
			if err != nil {
				return term{}, err
			}
			return e.result(target, w.value, w.safe), nil
		}
	}
	return term{}, unsupported(n, "defined conversion requires immediate base")
}

func (e *encoder) definedBinary(n *ast.InfixExpression, typ *types.Type, a, b term) (term, error) {
	base := types.ScalarBase(a.typ)
	nominal := a.typ
	a.typ, b.typ = base, base
	if base.Kind() == types.Float {
		result := typ
		if types.Equal(typ, nominal) {
			result = base
		}
		out, err := e.floatBinary(n, result, a, b)
		if err == nil {
			out.typ = typ
		}
		return out, err
	}
	switch n.Operator {
	case "==", "!=", "<", "<=", ">", ">=":
		return e.compare(n, typ, a, b)
	case "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>":
		if base.Kind() != types.Integer || !types.Equal(typ, nominal) {
			return term{}, unsupported(n, "defined arithmetic result")
		}
		out := e.arithmetic(n.Operator, base, a, b)
		out.typ = typ
		return out, nil
	default:
		return term{}, unsupported(n, "defined scalar operator")
	}
}
