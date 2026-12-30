package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/types"
)

// Fitting applies only to literal syntax, never an already computed
// primitive value or a distinct nominal value. A chain uses the same
// literal rule at every explicitly declared base level.
func fitsDefinedLiteral(expr ast.Expression, t *types.Type) bool {
	if t.Kind() != types.Defined {
		return false
	}
	base := types.ScalarBase(t)
	switch expr.(type) {
	case *ast.StringLiteral:
		return types.Equal(base, types.Text)
	case *ast.Boolean:
		return types.Equal(base, types.Bool)
	default:
		return types.RuntimeNumeric(base) && literalfit.NumericLiteral(expr)
	}
}

func scalarLiteral(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.StringLiteral, *ast.Boolean:
		return true
	default:
		return literalfit.NumericLiteral(expr)
	}
}
