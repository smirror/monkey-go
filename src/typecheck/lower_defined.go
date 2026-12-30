package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// Materialize a checked contextual scalar literal and construct each
// immediate nominal layer, from the primitive outward. Do not lower the source node
// again: its checked type is the defined type, not the underlying number.
func lowerDefinedLiteral(expr ast.Expression, typ *types.Type) ast.Expression {
	base := typ.DefinedBase()
	value := definedBaseLiteral(expr, base)
	if value == nil {
		value = ast.Modify(expr, func(n ast.Node) ast.Node { return n }).(ast.Expression)
		if prefix, ok := value.(*ast.PrefixExpression); ok {
			if fitted := literalfit.Materialize(prefix.Right, base); fitted != nil {
				prefix.Right = fitted
			}
		}
	}
	tok := token.Token{Type: token.IDENT, Literal: typ.DefinedName(), Span: expr.Span()}
	name := &ast.Identifier{Token: tok, Value: tok.Literal}
	ast.SetSpan(name, expr.Span())
	out := &ast.CallExpression{Token: tok, Function: name, Arguments: []ast.Expression{value}, ConversionTarget: typ}
	ast.SetSpan(out, expr.Span())
	return out
}

func definedBaseLiteral(expr ast.Expression, base *types.Type) ast.Expression {
	if base.Kind() == types.Defined {
		return lowerDefinedLiteral(expr, base)
	}
	return literalfit.Materialize(expr, base)
}
