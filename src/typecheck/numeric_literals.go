package typecheck

import (
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Only literals may fit a different expected numeric type. Keep the checked
// type on the original AST for the future typed execution lowering pass.
func (c *checker) integerLiteral(node *ast.IntegerLiteral, expected *types.Type) *types.Type {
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
