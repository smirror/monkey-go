package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// The immediate base can be structural (e.g. a tuple or function) and
// need not have a callable name. Lower this like any other explicit cast.
func (c *checker) underlyingConversion(node *ast.CallExpression, ret *returns) *types.Type {
	if !c.arity(node, 1, 1) {
		return nil
	}
	input := c.solver.Resolve(c.expression(node.Arguments[0], nil, ret))
	if input.Kind() != types.Defined {
		c.errorAt(node.Span(), "underlying requires an independent type, got %s", Display(input))
		return nil
	}
	base := input.DefinedBase()
	c.note(node.Function, base)
	return base
}

func definedConversionHint(expr ast.Expression, target *types.Type) *types.Type {
	if fitsDefinedLiteral(expr, target) {
		return target.DefinedBase()
	}
	base := target.DefinedBase()
	if contextualBaseLiteral(expr, base) {
		return base
	}
	return wideLiteralHint(expr)
}

// Only constructors whose shape already agrees with the immediate base
// receive a contextual type. A computed value is never silently converted
// or narrowed merely because its destination is a defined type.
func contextualBaseLiteral(expr ast.Expression, base *types.Type) bool {
	switch expr.(type) {
	case *ast.ArrayLiteral:
		return base.Kind() == types.Array
	case *ast.MatrixLiteral:
		return base.Kind() == types.Matrix
	case *ast.HashMapLiteral:
		return base.Kind() == types.HashMap
	case *ast.TupleLiteral:
		return base.Kind() == types.Tuple
	case *ast.RecordLiteral:
		return base.Kind() == types.Struct
	case *ast.FunctionLiteral:
		return base.Kind() == types.Function || base.Kind() == types.Quantified
	default:
		return false
	}
}

func (c *checker) conversionError(node *ast.CallExpression, actual, target *types.Type) {
	if aggregateConversionRequiresWrapper(actual, target) {
		c.errorAt(node.Span(), "type %s is not a scalar conversion target; unwrapping requires its defined type", Display(target))
		return
	}
	c.errorAt(node.Span(), "cannot convert %s to %s", Display(actual), Display(target))
}

func aggregateConversionRequiresWrapper(actual, target *types.Type) bool {
	if types.ScalarConversionTarget(target) {
		return false
	}
	return actual.Kind() != types.Defined && target.Kind() != types.Defined
}
