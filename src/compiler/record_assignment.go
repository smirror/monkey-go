package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/token"
)

func (c *compiler) recordAssignment(node *ast.InfixExpression) {
	path := ast.AssignmentPathOf(node.Left)
	if path.Root == nil || len(path.Steps) == 0 {
		c.fail(node, "unsupported compiled assignment target")
		return
	}
	if indexedPath(path) {
		c.mixedAssignment(node, path)
		return
	}
	index, ok := c.recordPath(node, path)
	if !ok {
		return
	}
	c.expression(path.Root)
	c.emit(bytecode.RecordCapture, index, node.Left.Span())
	c.recordAssignmentValue(node)
	c.emit(bytecode.RecordCommit, index, node.Token.Span)
}

func (c *compiler) recordPath(node *ast.InfixExpression, path ast.AssignmentPath) (uint32, bool) {
	slot, ok := c.slot(path.Root)
	if !ok {
		return 0, false
	}
	if len(c.program.RecordPaths) >= bytecode.MaxSlots {
		c.fail(node, "record path limit exceeded")
		return 0, false
	}
	steps, ok := c.recordPathSteps(path)
	if !ok {
		return 0, false
	}
	index := uint32(len(c.program.RecordPaths))
	c.program.RecordPaths = append(c.program.RecordPaths, bytecode.RecordPath{Slot: slot, Steps: steps})
	return index, true
}

func (c *compiler) recordPathSteps(path ast.AssignmentPath) ([]uint32, bool) {
	layout := c.nodeType(path.Root)
	var steps []uint32
	for _, step := range path.Steps {
		field, ok := step.(*ast.FieldExpression)
		if !ok {
			c.fail(step, "unsupported compiled assignment target: indexed path")
			return nil, false
		}
		index, ok := c.recordPlan(field, layout, []string{field.Name.Literal})
		if !ok {
			return nil, false
		}
		steps = append(steps, index)
		layout = c.nodeType(field)
	}
	return steps, true
}

func (c *compiler) recordAssignmentValue(node *ast.InfixExpression) {
	if node.Operator == "=" {
		c.emit(bytecode.Pop, 0, node.Left.Span())
		c.expression(node.Right)
		return
	}
	operand, valid := bytecode.BinaryOperand(token.CompoundOperator(node.Operator))
	if _, checked := c.checked.Operations[node]; !valid || !checked {
		c.fail(node, "missing checked compound operator")
		return
	}
	c.expression(node.Right)
	c.emit(bytecode.Binary, operand, node.Token.Span)
}
