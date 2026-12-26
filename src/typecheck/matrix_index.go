package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) matrixRead(matrix *types.Type, indices []ast.Expression, optionalRow bool, site ast.Expression, ret *returns) *types.Type {
	if len(indices) != 2 {
		c.errorAt(site.Span(), "matrix subscript requires exactly two coordinates")
		return nil
	}
	row := c.subscriptCoordinate(indices[0], optionalRow, ret)
	c.require(row, types.I64, indices[0].Span())
	if row.Kind() == types.Never {
		c.checkUnreachable(indices[1:], types.I64, ret)
		if optionalRow {
			return types.NoneType
		}
		return row
	}
	column := c.subscriptCoordinate(indices[1], true, ret)
	c.require(column, types.I64, indices[1].Span())
	if column.Kind() == types.Never {
		return types.NoneType
	}
	return c.join(matrix.Arguments()[0], types.NoneType)
}

func (c *checker) matrixWrite(matrix *types.Type, indices []ast.Expression, site ast.Expression, ret *returns) *types.Type {
	if len(indices) != 2 {
		c.errorAt(site.Span(), "matrix subscript requires exactly two coordinates")
		return nil
	}
	exits := false
	for _, index := range indices {
		value := c.expression(index, types.I64, ret)
		exits = exits || value.Kind() == types.Never
	}
	if exits {
		return types.NeverType
	}
	return matrix.Arguments()[0]
}
