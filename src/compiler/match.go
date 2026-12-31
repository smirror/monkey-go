package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
)

func (c *compiler) matchExpression(node *ast.MatchExpression) {
	if c.program.Slots >= bytecode.MaxSlots {
		c.fail(node, "match subject slot limit exceeded")
		return
	}
	subject := c.program.Slots
	c.program.Slots++
	c.expression(node.Subject)
	c.emit(bytecode.Bind, subject, node.Subject.Span())
	c.emit(bytecode.Pop, 0, node.Subject.Span())
	var ends []int
	for _, arm := range node.Arms {
		ends = append(ends, c.matchArm(arm, subject))
		if c.failure != nil {
			return
		}
	}
	c.emit(bytecode.MatchFail, 0, node.Span())
	for _, end := range ends {
		c.patch(end)
	}
}

func (c *compiler) matchArm(arm ast.MatchArm, subject uint32) int {
	c.emit(bytecode.Load, subject, arm.Pattern.Span())
	c.patternTest(arm.Pattern)
	if c.failure != nil {
		return 0
	}
	skip := c.emit(bytecode.JumpFalse, 0, arm.Pattern.Span())
	guardSkip := -1
	if arm.Guard != nil {
		c.expression(arm.Guard)
		guardSkip = c.emit(bytecode.JumpFalse, 0, arm.Guard.Span())
	}
	c.block(arm.Body)
	end := c.emit(bytecode.Jump, 0, arm.Body.Span())
	c.patch(skip)
	if guardSkip >= 0 {
		c.patch(guardSkip)
	}
	return end
}

type matchBuilder struct {
	steps    bytecode.PatternPlan
	literals []ast.Expression
}

func (c *compiler) patternTest(pattern *ast.Pattern) {
	if len(c.program.Matches) >= bytecode.MaxSlots {
		c.fail(pattern, "match plan limit exceeded")
		return
	}
	var b matchBuilder
	c.matchSteps(pattern, &b)
	if c.failure != nil {
		return
	}
	index := uint32(len(c.program.Matches))
	c.program.Matches = append(c.program.Matches, bytecode.MatchPlan{Steps: b.steps, Literals: uint32(len(b.literals))})
	for _, literal := range b.literals {
		c.expression(literal)
	}
	c.emit(bytecode.MatchPattern, index, pattern.Span())
}

func (c *compiler) matchSteps(pattern *ast.Pattern, b *matchBuilder) {
	if c.failure != nil {
		return
	}
	if len(b.steps) >= bytecode.MaxStack {
		c.fail(pattern, "match pattern size limit exceeded")
		return
	}
	step, ok := c.matchStep(pattern, b)
	if !ok {
		return
	}
	b.steps = append(b.steps, step)
	if pattern.Payload != nil {
		c.matchSteps(pattern.Payload, b)
	}
	for _, child := range pattern.Elements {
		c.matchSteps(child, b)
	}
}

func (c *compiler) matchStep(p *ast.Pattern, b *matchBuilder) (bytecode.PatternStep, bool) {
	switch p.Kind {
	case ast.EnumPattern:
		index, ok := c.enumPlan(p, c.nodeType(p.EnumType), p.Variant.Literal, len(p.Elements))
		return bytecode.PatternStep{Kind: bytecode.PatternEnum, Arg: index}, ok
	case ast.LiteralPattern:
		index := uint32(len(b.literals))
		b.literals = append(b.literals, p.Literal)
		return bytecode.PatternStep{Kind: bytecode.PatternLiteral, Arg: index}, true
	case ast.NonePattern:
		return bytecode.PatternStep{Kind: bytecode.PatternNone}, true
	case ast.SomePattern:
		return bytecode.PatternStep{Kind: bytecode.PatternSome}, true
	case ast.OkPattern:
		return bytecode.PatternStep{Kind: bytecode.PatternOk}, true
	case ast.ErrPattern:
		return bytecode.PatternStep{Kind: bytecode.PatternErr}, true
	default:
		return c.patternStep(p)
	}
}
