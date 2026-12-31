package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func indexedPath(path ast.AssignmentPath) bool {
	for _, step := range path.Steps {
		if _, ok := step.(*ast.IndexExpression); ok {
			return true
		}
	}
	return false
}

func (c *compiler) mixedAssignment(node *ast.InfixExpression, path ast.AssignmentPath) {
	slot, ok := c.slot(path.Root)
	if !ok {
		return
	}
	c.expression(path.Root)
	c.emit(bytecode.UpdateBegin, slot, path.Root.Span())
	layout := c.nodeType(path.Root)
	for i, step := range path.Steps {
		insert := node.Operator == "=" && i == len(path.Steps)-1
		if !c.mixedStep(step, layout, insert, node.Token.Span) {
			return
		}
		layout = c.nodeType(step)
	}
	c.recordAssignmentValue(node)
	c.emit(bytecode.UpdateCommit, slot, node.Token.Span)
}

func (c *compiler) mixedStep(step ast.Expression, layout *types.Type, insert bool, span token.Span) bool {
	switch n := step.(type) {
	case *ast.FieldExpression:
		index, ok := c.recordPlan(n, layout, []string{n.Name.Literal})
		if !ok {
			return false
		}
		c.emit(bytecode.UpdateField, index, n.Name.Span)
		return true
	case *ast.IndexExpression:
		return c.mixedIndices(n, layout, insert, span)
	default:
		c.fail(step, "invalid compiled assignment path")
		return false
	}
}

func (c *compiler) mixedIndices(node *ast.IndexExpression, layout *types.Type, insert bool, span token.Span) bool {
	indices := node.Indices()
	for i, coordinate := range indices {
		if layout.Kind() == types.Matrix || layout.Kind() == types.Tensor {
			c.updateCoordinates(indices[i:], span)
			return true
		}
		element := indexedElement(layout)
		if element == nil {
			c.fail(node, "compiled indexed update requires Array or HashMap")
			return false
		}
		c.expression(coordinate)
		var flag uint32
		if insert && i == len(indices)-1 {
			flag = 1
		}
		c.emit(bytecode.UpdateIndex, flag, coordinate.Span())
		layout = element
	}
	return true
}

func indexedElement(layout *types.Type) *types.Type {
	switch layout.Kind() {
	case types.Array:
		return layout.Arguments()[0]
	case types.HashMap:
		return layout.Arguments()[1]
	default:
		return nil
	}
}
