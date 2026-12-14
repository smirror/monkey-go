package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
)

func (c *compiler) destructureDeclaration(node *ast.DestructureStatement) {
	c.expression(node.Value)
	c.destructurePattern(node.Pattern)
}

func (c *compiler) iterationSlot(node *ast.ForInStatement) (uint32, bool) {
	if node.Pattern == nil {
		return c.allocateSlot(node.Variable)
	}
	// Anonymous subject slot is never a source binding or a capture.
	if c.program.Slots >= bytecode.MaxSlots {
		c.fail(node, "iteration subject slot limit exceeded")
		return 0, false
	}
	slot := c.program.Slots
	c.program.Slots++
	return slot, true
}

func (c *compiler) destructurePattern(pattern *ast.Pattern) {
	if c.failure != nil {
		return
	}
	if len(c.program.Patterns) >= bytecode.MaxSlots {
		c.fail(pattern, "pattern table limit exceeded")
		return
	}
	var plan bytecode.PatternPlan
	c.patternSteps(pattern, &plan)
	if c.failure != nil {
		return
	}
	index := uint32(len(c.program.Patterns))
	c.program.Patterns = append(c.program.Patterns, plan)
	c.emit(bytecode.Destructure, index, pattern.Span())
}

func (c *compiler) patternSteps(p *ast.Pattern, plan *bytecode.PatternPlan) {
	if c.failure != nil {
		return
	}
	if len(*plan) >= bytecode.MaxStack {
		c.fail(p, "pattern size limit exceeded")
		return
	}
	step, ok := c.patternStep(p)
	if !ok {
		return
	}
	*plan = append(*plan, step)
	for _, child := range p.Elements {
		c.patternSteps(child, plan)
	}
}

func (c *compiler) patternStep(p *ast.Pattern) (bytecode.PatternStep, bool) {
	switch p.Kind {
	case ast.BindingPattern:
		slot, ok := c.allocateSlot(p.Name)
		return bytecode.PatternStep{Kind: bytecode.PatternBind, Arg: slot}, ok
	case ast.TuplePattern:
		return bytecode.PatternStep{Kind: bytecode.PatternTuple, Arg: uint32(len(p.Elements))}, true
	case ast.StructPattern:
		return c.structPatternStep(p)
	case ast.WildcardPattern:
		return bytecode.PatternStep{Kind: bytecode.PatternIgnore}, true
	case ast.LiteralPattern:
		if _, ok := p.Literal.(*ast.UnitLiteral); ok {
			return bytecode.PatternStep{Kind: bytecode.PatternUnit}, true
		}
	}
	c.fail(p, "compiled destructuring supports tuple, struct, binding, wildcard and Unit patterns only")
	return bytecode.PatternStep{}, false
}
