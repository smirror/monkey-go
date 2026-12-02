package semantic

import "monkey-go/src/ast"

func (r *resolver) matchExpression(node *ast.MatchExpression, ctx context) {
	r.expression(node.Subject, ctx)
	for _, arm := range node.Arms {
		local := ctx
		local.scope = r.child(ctx.scope, MatchScope, ctx.scope.info.Frame)
		for _, binder := range arm.Pattern.Binders() {
			r.declare(declaration{name: binder, kind: PatternBinding}, local)
		}
		r.block(arm.Body, local)
	}
}
