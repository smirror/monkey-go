package typecheck

import (
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/types"
)

// Only literals may fit a different expected numeric type. Keep the checked
// type on the original AST for the future typed execution lowering pass.
func (c *checker) integerLiteral(node *ast.IntegerLiteral, expected *types.Type) *types.Type {
	if typ, handled := c.fixedLiteral(node, expected); handled {
		return typ
	}
	if !types.Equal(expected, types.F64) {
		return types.I64
	}
	_, accuracy := new(big.Float).SetInt64(node.Value).Float64()
	if accuracy != big.Exact {
		c.errorAt(node.Span(), "integer literal is not exactly representable as f64")
		return nil
	}
	return types.F64
}

func prefixHint(node *ast.PrefixExpression, expected *types.Type) *types.Type {
	if node.Operator == "~" {
		return bitHint(node.Right, expected)
	}
	if node.Operator == "!" {
		return types.Bool
	}
	// Unary minus on an integer literal is also a literal fitting context;
	// neither an identifier nor a computed expression can use this rule.
	if node.Operator == "-" {
		if _, ok := node.Right.(*ast.IntegerLiteral); ok {
			return expected
		}
	}
	return nil
}

func (c *checker) fixedLiteral(node ast.Expression, expected *types.Type) (*types.Type, bool) {
	value, err := literalfit.Fixed(node, expected)
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
		return nil, true
	}
	if value == nil {
		return nil, false
	}
	if prefix, ok := node.(*ast.PrefixExpression); ok {
		// A signed literal is checked as a whole. In particular the
		// positive magnitude of the i32 minimum need not fit i32.
		c.expression(prefix.Right, nil, nil)
	}
	return expected, true
}

func (c *checker) floatLiteral(node *ast.FloatLiteral, expected *types.Type) *types.Type {
	if typ, handled := c.fixedLiteral(node, expected); handled {
		return typ
	}
	return types.F64
}

func numericOperandHint(expr ast.Expression, other *types.Type) *types.Type {
	if fitsDefinedLiteral(expr, other) {
		return other
	}
	if types.FixedNumeric(other) && literalfit.NumericLiteral(expr) {
		return other
	}
	return nil
}

func (c *checker) wideLiteral(node ast.Expression, expected *types.Type) *types.Type {
	target := expected
	if !types.RuntimeNumeric(target) {
		target = types.I64
	}
	_, err := literalfit.MaterializeWide(node, target)
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
		return nil
	}
	return target
}

// Explicit conversions and literal patterns can use a wide integer
// literal's exact value without changing the ordinary i64 default.
func wideLiteralHint(node ast.Expression) *types.Type {
	if !literalfit.WideLiteral(node) {
		return nil
	}
	value, ok := literalfit.IntegerValue(node)
	if !ok {
		return nil
	}
	for _, typ := range []*types.Type{types.I64, types.I128, types.U128} {
		if types.IntegerFitsBig(typ, value) {
			return typ
		}
	}
	return nil
}
