package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) recordPlan(site ast.Node, layout *types.Type, fields []string) (uint32, bool) {
	if !bytecode.ValidRecordLayout(layout) {
		c.fail(site, "compiled record requires a concrete nominal struct")
		return 0, false
	}
	if len(c.program.Records) >= bytecode.MaxSlots {
		c.fail(site, "record plan limit exceeded")
		return 0, false
	}
	index := uint32(len(c.program.Records))
	c.program.Records = append(c.program.Records, bytecode.RecordPlan{Layout: layout, Fields: fields})
	return index, true
}

func (c *compiler) recordExpression(node ast.Expression) {
	switch n := node.(type) {
	case *ast.MacroExpansion:
		c.macroExpansion(n)
	case *ast.PropagateExpression:
		c.expression(n.Operand)
		c.emit(bytecode.Propagate, 0, n.Span())
	case *ast.MatchExpression:
		c.matchExpression(n)
	case *ast.RecordLiteral:
		c.recordLiteral(n)
	case *ast.FieldExpression:
		c.recordField(n)
	default:
		c.fail(node, "unsupported compiled expression %T", node)
	}
}

func (c *compiler) recordLiteral(node *ast.RecordLiteral) {
	fields := make([]string, len(node.Fields))
	for i, field := range node.Fields {
		fields[i] = field.Name.Literal
	}
	index, ok := c.recordPlan(node, c.nodeType(node.Type), fields)
	if !ok {
		return
	}
	for _, field := range node.Fields {
		c.expression(field.Value)
	}
	c.emit(bytecode.RecordNew, index, node.Span())
}

func (c *compiler) recordField(node *ast.FieldExpression) {
	if target := c.checked.NumericParser(node); target != nil {
		c.emit(bytecode.NumericParser, c.typeTarget(target), node.Span())
		return
	}
	if c.associatedField(node, c.nodeType(node)) {
		return
	}
	if c.checked.Analysis.TypeMembers[node] {
		if c.constructor(node, nil, node.Span()) {
			return
		}
		c.fail(node, "compiled type member requires interpreter")
		return
	}
	layout := c.nodeType(node.Left)
	if layout.IsModuleNamespace() {
		if !c.moduleField(node, layout, c.nodeType(node)) {
			c.fail(node, "compiled module member is unavailable")
		}
		return
	}
	c.projectField(node, layout)
}

func (c *compiler) projectField(node *ast.FieldExpression, layout *types.Type) {
	index, ok := c.recordPlan(node, layout, []string{node.Name.Literal})
	if !ok {
		return
	}
	c.expression(node.Left)
	c.emit(bytecode.RecordField, index, node.Span())
	_, poly, _ := layout.FieldIndex(node.Name.Literal)
	if poly.Kind() == types.Quantified && c.nodeType(node).Kind() == types.Function {
		c.resolveGeneric(poly, c.nodeType(node), node)
	}
}

func (c *compiler) structPatternStep(p *ast.Pattern) (bytecode.PatternStep, bool) {
	fields := make([]string, len(p.FieldNames))
	for i, field := range p.FieldNames {
		fields[i] = field.Literal
	}
	index, ok := c.recordPlan(p, c.nodeType(p.StructType), fields)
	return bytecode.PatternStep{Kind: bytecode.PatternRecord, Arg: index}, ok
}
