package typecheck

import (
	"monkey-go/ast"
	"monkey-go/types"
)

func (c *checker) matchExpression(node *ast.MatchExpression, expected *types.Type, ret *returns) *types.Type {
	subject := c.expression(node.Subject, nil, ret)
	if subject == nil {
		return nil
	}
	if subject.Kind() == types.Never {
		c.errorAt(node.Subject.Span(), "match subject has no normal value")
		return subject
	}
	remaining := regionsForType(c.solver.Resolve(subject))
	base := c.flow
	var values []*types.Type
	var after flowFacts
	for _, arm := range node.Arms {
		matched, rest := splitRegions(remaining, arm.Pattern)
		if len(matched) == 0 {
			c.errorAt(arm.Pattern.Span(), "unreachable or incompatible match pattern: %s", arm.Pattern.String())
			continue
		}
		remaining = rest
		c.bindPattern(arm.Pattern, matched, ret)
		facts := base
		if name, ok := node.Subject.(*ast.Identifier); ok {
			facts = c.refineBinding(name, base, func(*types.Type) *types.Type { return regionsType(matched) })
		}
		value, flow := c.inFlow(facts, func() *types.Type {
			return c.blockExpected(arm.Body, expected, ret)
		})
		if expected != nil {
			c.require(value, expected, arm.Body.Span())
		}
		values = append(values, value)
		if value.Kind() != types.Never {
			if after == nil {
				after = flow
			} else {
				after = mergeFlow(after, flow)
			}
		}
	}
	if len(remaining) != 0 {
		c.errorAt(node.Span(), "non-exhaustive match; add a missing pattern or wildcard")
	}
	if after != nil {
		c.flow = after
	}
	return c.join(values...)
}

func (c *checker) bindPattern(pattern *ast.Pattern, matched []patternRegion, ret *returns) {
	typ := regionsType(matched)
	c.note(pattern, typ)
	switch pattern.Kind {
	case ast.BindingPattern:
		c.bind(pattern.Name, typ)
	case ast.LiteralPattern:
		c.expression(pattern.Literal, nil, ret)
	case ast.SomePattern, ast.OkPattern, ast.ErrPattern:
		children := make([]patternRegion, 0, len(matched))
		for _, region := range matched {
			if region.child != nil {
				children = append(children, *region.child)
			}
		}
		c.bindPattern(pattern.Payload, children, ret)
	}
}

func regionsType(regions []patternRegion) *types.Type {
	alternatives := make([]*types.Type, len(regions))
	for i, region := range regions {
		alternatives[i] = region.typ
	}
	typ, _ := types.Join(alternatives...)
	return typ
}
