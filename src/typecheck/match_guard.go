package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func hasMatchGuard(arms []ast.MatchArm) bool {
	for _, arm := range arms {
		if arm.Guard != nil {
			return true
		}
	}
	return false
}

// A failed guard may change a mutable subject binding, but the match
// still tests the original subject snapshot. Do not narrow its new value.
func (c *checker) mutableGuardSubject(ctx matchContext, name *ast.Identifier) bool {
	id := c.result.Analysis.References[name].Binding
	return ctx.guarded && c.result.Analysis.Bindings[id].Mutable
}

func (c *checker) checkGuardedBody(arm ast.MatchArm, ctx matchContext) *types.Type {
	if arm.Guard == nil {
		return c.blockExpected(arm.Body, ctx.expected, ctx.ret)
	}
	guard := c.expression(arm.Guard, types.Bool, ctx.ret)
	c.flow = c.refineCondition(arm.Guard, true, c.flow)
	body := c.blockExpected(arm.Body, ctx.expected, ctx.ret)
	if guard.Kind() == types.Never {
		return guard
	}
	return body
}
