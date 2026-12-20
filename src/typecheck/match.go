package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

type matchContext struct {
	subject    ast.Expression
	expected   *types.Type
	ret        *returns
	base       flowFacts
	guarded    bool
	refutable  *ast.Pattern // the explicit pattern in if let or while let
}

type matchCheck struct {
	remaining []matchRegion
	values    []*types.Type
	normal    *flowBranch
}

func (c *checker) matchExpression(node *ast.MatchExpression, expected *types.Type, ret *returns) *types.Type {
	subject := c.expression(node.Subject, nil, ret)
	if subject == nil {
		return nil
	}
	regions := matchRegions(c.solver.Resolve(subject))
	if len(regions) == 0 {
		c.errorAt(node.Subject.Span(), "match subject has no normal value")
		return types.NeverType
	}
	ctx := matchContext{subject: node.Subject, expected: expected, ret: ret, base: c.flow}
	if node.Token.Type == token.IF {
		ctx.refutable = node.Arms[0].Pattern
	}
	ctx.guarded = hasMatchGuard(node.Arms)
	if ctx.guarded { ctx.base = c.withoutMutableFacts(ctx.base) }
	before := len(c.result.Diagnostics)
	result := c.checkMatchArms(node.Arms, regions, ctx)
	if len(c.result.Diagnostics) != before {
		c.needElements(subject)
	}
	if len(result.remaining) != 0 {
		c.errorAt(node.Span(), "non-exhaustive match; add a missing pattern or wildcard")
	}
	if result.normal != nil {
		c.flow = result.normal.facts
	}
	return c.join(result.values...)
}

func (c *checker) checkMatchArms(arms []ast.MatchArm, regions []matchRegion, ctx matchContext) matchCheck {
	result := matchCheck{remaining: regions}
	for _, arm := range arms {
		pattern, ok := c.resolveMatchPattern(arm.Pattern)
		if !ok {
			continue
		}
		matched, rest := splitMatchRegions(result.remaining, pattern)
		if len(matched) == 0 {
			c.errorAt(arm.Pattern.Span(), "unreachable or incompatible match pattern: %s", arm.Pattern.String())
			continue
		}
		if arm.Pattern == ctx.refutable && len(rest) == 0 {
			c.errorAt(arm.Pattern.Span(), "conditional let requires a pattern that can fail")
			result.remaining = nil
			break
		}
		if arm.Guard == nil { result.remaining = rest }
		branch := c.checkMatchArm(arm, matched, ctx)
		if arm.Guard != nil { ctx.base = c.withoutMutableFacts(ctx.base) }
		result.addBranch(branch)
	}
	return result
}

func (m *matchCheck) addBranch(branch flowBranch) {
	m.values = append(m.values, branch.typ)
	if branch.typ.Kind() == types.Never {
		return
	}
	if m.normal == nil {
		m.normal = &branch
		return
	}
	m.normal.facts = mergeFlow(m.normal.facts, branch.facts)
}

func (c *checker) checkMatchArm(arm ast.MatchArm, matched []matchRegion, ctx matchContext) flowBranch {
	c.bindPattern(arm.Pattern, matched)
	c.checkNoneBinding(arm.Pattern, matched)
	facts := ctx.base
	if name, ok := ctx.subject.(*ast.Identifier); ok && !c.mutableGuardSubject(ctx, name) {
		facts = c.refineBinding(name, facts, func(*types.Type) *types.Type { return regionsType(matched) })
	}
	value, flow := c.inFlow(facts, func() *types.Type {
		return c.checkGuardedBody(arm, ctx)
	})
	if ctx.expected != nil {
		c.require(value, ctx.expected, arm.Body.Span())
	}
	return flowBranch{typ: value, facts: flow}
}

func (c *checker) bindPattern(pattern *ast.Pattern, matched []matchRegion) {
	typ := regionsType(matched)
	c.note(pattern, typ)
	if pattern.Kind == ast.BindingPattern {
		c.bind(pattern.Name, typ)
	}
	if pattern.Kind == ast.LiteralPattern {
		c.expression(pattern.Literal, wideLiteralHint(pattern.Literal), nil)
	}
	if pattern.Payload != nil {
		c.bindPattern(pattern.Payload, regionPayloads(matched))
	}
	for i, element := range pattern.Elements {
		c.bindPattern(element, tupleFieldRegions(matched, patternFieldIndex(pattern,typ,i)))
	}
}
