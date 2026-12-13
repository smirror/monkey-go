package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) matrix(node *ast.MatrixLiteral, expected *types.Type, ret *returns) *types.Type {
	if !node.ValidShape() {
		c.errorAt(node.Span(), "invalid rectangular matrix shape")
		return nil
	}
	element := sequenceLiteralElement(expected, types.Matrix)
	values := make([]*types.Type, len(node.Elements))
	exits := false
	for i, expr := range node.Elements {
		values[i] = c.expression(expr, element, ret)
		exits = exits || values[i].Kind() == types.Never
	}
	if exits {
		return types.NeverType
	}
	if element == nil {
		element = c.collectionElement(values)
	}
	return construct(types.Matrix, element)
}
