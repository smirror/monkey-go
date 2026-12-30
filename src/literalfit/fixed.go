// Package literalfit implements contextual numeric literal fitting shared
// by the checker, interpreter lowering, and compile-time evaluation.
package literalfit

import (
	"fmt"
	"math"
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/fixedint"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strconv"
)

func literalSource(expr ast.Expression) (ast.Expression, bool) {
	if prefix, ok := expr.(*ast.PrefixExpression); ok && prefix.Operator == "-" {
		return prefix.Right, true
	}
	return expr, false
}

func IntegerLiteral(expr ast.Expression) bool {
	source, _ := literalSource(expr)
	switch source.(type) {
	case *ast.IntegerLiteral, *ast.WideIntegerLiteral:
		return true
	default:
		return false
	}
}

func NumericLiteral(expr ast.Expression) bool {
	source, _ := literalSource(expr)
	switch source.(type) {
	case *ast.IntegerLiteral, *ast.WideIntegerLiteral, *ast.FloatLiteral:
		return true
	default:
		return false
	}
}

func WideLiteral(expr ast.Expression) bool {
	source, _ := literalSource(expr)
	_, ok := source.(*ast.WideIntegerLiteral)
	return ok
}

// IntegerValue returns a fresh signed integer for a direct literal or unary
// minus on a literal, not a computed expression.
func IntegerValue(expr ast.Expression) (*big.Int, bool) {
	source, negative := literalSource(expr)
	var value *big.Int
	switch n := source.(type) {
	case *ast.IntegerLiteral:
		value = big.NewInt(n.Value)
	case *ast.WideIntegerLiteral:
		var ok bool
		value, ok = new(big.Int).SetString(n.Magnitude, 10)
		if !ok {
			return nil, false
		}
	default:
		return nil, false
	}
	if negative {
		value.Neg(value)
	}
	return value, true
}

// Fixed preserves width and parses decimal f32 text directly to binary32.
func Fixed(expr ast.Expression, expected *types.Type) (*ast.FixedLiteral, error) {
	if !types.FixedNumeric(expected) || !NumericLiteral(expr) {
		return nil, nil
	}
	out := &ast.FixedLiteral{Descriptor: expected}
	source, negative := literalSource(expr)
	if integer, ok := IntegerValue(expr); ok {
		if expected.Kind() == types.Integer {
			if !types.IntegerFitsBig(expected, integer) {
				return nil, fmt.Errorf("integer literal out of range for %s", expected)
			}
			out.Integer, _ = fixedint.FromBig(integer) // checked width above
			out.Token = token.Token{Type: token.INT, Literal: integer.String(), Span: expr.Span()}
		} else {
			f, accuracy := new(big.Float).SetInt(integer).Float32()
			if accuracy != big.Exact || math.IsInf(float64(f), 0) {
				return nil, fmt.Errorf("integer literal is not exactly representable as f32")
			}
			if integer.Sign() == 0 && negative {
				f = float32(math.Copysign(0, -1))
			}
			out.Float = f
			out.Token = token.Token{Type: token.FLOAT, Literal: strconv.FormatFloat(float64(f), 'g', -1, 32), Span: expr.Span()}
		}
	} else if n, ok := source.(*ast.FloatLiteral); ok && types.Equal(expected, types.F32) {
		text := n.Token.Literal
		if text == "" {
			text = strconv.FormatFloat(n.Value, 'g', -1, 64)
		}
		if negative {
			text = "-" + text
		}
		value, err := strconv.ParseFloat(text, 32)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("float literal out of range for f32")
		}
		out.Float = float32(value)
		out.Token = token.Token{Type: token.FLOAT, Literal: text, Span: expr.Span()}
	} else {
		return nil, nil
	}
	ast.SetSpan(out, expr.Span())
	return out, nil
}

// MaterializeWide checks the whole signed source magnitude. In particular,
// -2^63 is a valid i64 literal even though its positive magnitude is not.
func MaterializeWide(expr ast.Expression, typ *types.Type) (ast.Expression, error) {
	if !WideLiteral(expr) {
		return nil, nil
	}
	if types.FixedNumeric(typ) {
		return Fixed(expr, typ)
	}
	integer, ok := IntegerValue(expr)
	if !ok {
		return nil, fmt.Errorf("invalid integer literal")
	}
	tok := token.Token{Type: token.INT, Literal: integer.String(), Span: expr.Span()}
	if types.Equal(typ, types.F64) {
		f, accuracy := new(big.Float).SetInt(integer).Float64()
		if accuracy != big.Exact || math.IsInf(f, 0) {
			return nil, fmt.Errorf("integer literal is not exactly representable as f64")
		}
		tok.Type = token.FLOAT
		out := &ast.FloatLiteral{Token: tok, Value: f}
		ast.SetSpan(out, expr.Span())
		return out, nil
	}
	if !integer.IsInt64() {
		return nil, fmt.Errorf("integer literal out of range for i64; provide a wider integer type")
	}
	out := &ast.IntegerLiteral{Token: tok, Value: integer.Int64()}
	ast.SetSpan(out, expr.Span())
	return out, nil
}

// Materialize operates on successfully checked source, not runtime values.
func Materialize(expr ast.Expression, typ *types.Type) ast.Expression {
	if WideLiteral(expr) {
		if out, err := MaterializeWide(expr, typ); err == nil {
			return out
		}
		return nil
	}
	if fixed, err := Fixed(expr, typ); err == nil && fixed != nil {
		return fixed
	}
	if n, ok := expr.(*ast.IntegerLiteral); ok && types.Equal(typ, types.F64) {
		tok := n.Token
		tok.Type = token.FLOAT
		out := &ast.FloatLiteral{Token: tok, Value: float64(n.Value)}
		ast.SetSpan(out, n.Span())
		return out
	}
	return nil
}
