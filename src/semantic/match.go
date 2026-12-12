package semantic

import "monkey-go/src/ast"

func (r *resolver) matchExpression(node *ast.MatchExpression, ctx context) {
	r.expression(node.Subject, ctx)
	for _, arm := range node.Arms {
		local := ctx
		local.scope = r.child(ctx.scope, MatchScope, ctx.scope.info.Frame)
		r.patternTypeSyntax(arm.Pattern,ctx)
		r.declarePattern(arm.Pattern, declaration{kind: PatternBinding}, local)
		r.expression(arm.Guard, local)
		r.block(arm.Body, local)
	}
}


func (r *resolver) declarePattern(pattern *ast.Pattern, binding declaration, ctx context) {
	if duplicate := pattern.DuplicateBinder(); duplicate != nil {
		r.errorAt(duplicate.Span(), "duplicate pattern binding: %s", duplicate.Value)
		return
	}
	for _, binder := range pattern.Binders() {
		binding.name = binder
		r.declare(binding, ctx)
	}
}
