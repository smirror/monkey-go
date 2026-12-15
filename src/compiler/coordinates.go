package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/token"
)

// Guard each coordinate before its expression runs. Missing intermediate
// lookups and dynamic rank mismatches leave None without further effects.
func (c *compiler) readCoordinates(node *ast.IndexExpression) {
	c.expression(node.Left)
	indices := node.Indices()
	c.emit(bytecode.IndexStart, uint32(len(indices)), node.Span())
	guards := make([]int, len(indices))
	for i, index := range indices {
		guards[i] = c.emit(bytecode.IndexGuard, 0, node.Span())
		c.expression(index)
		c.emit(bytecode.IndexAdvance, 0, node.Span())
	}
	for _, guard := range guards {
		c.patch(guard)
	}
}

func (c *compiler) updateCoordinates(indices []ast.Expression, span token.Span) {
	c.emit(bytecode.UpdateDense, uint32(len(indices)), span)
	for _, index := range indices {
		c.expression(index)
		c.emit(bytecode.IndexAdvance, 0, span)
	}
}
