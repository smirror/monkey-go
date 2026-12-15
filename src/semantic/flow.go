package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (r *resolver) conditional(node *ast.IfExpression, ctx context) {
	r.expression(node.Condition, ctx)
	left, right := ctx, ctx
	left.scope, right.scope = ctx.scope.fork(), ctx.scope.fork()
	r.block(node.Consequence, left)
	r.block(node.Alternative, right)
	if literal, ok := node.Condition.(*ast.Boolean); ok {
		if literal.Value {
			replaceNames(ctx.scope, left.scope)
		} else {
			replaceNames(ctx.scope, right.scope)
		}
		return
	}
	mergeScopes(ctx.scope, left.scope, right.scope)
}

func (r *resolver) shortCircuit(node *ast.InfixExpression, ctx context) {
	r.expression(node.Left, ctx)
	right := ctx
	right.scope = ctx.scope.fork()
	r.expression(node.Right, right)
	if literal, ok := node.Left.(*ast.Boolean); ok {
		if literal.Value == (node.Operator == token.AND) {
			replaceNames(ctx.scope, right.scope)
		}
		return
	}
	mergeScopes(ctx.scope, ctx.scope.fork(), right.scope)
}

// Each key and value is evaluated exactly once in source order.
func (r *resolver) hashMap(node *ast.HashMapLiteral, ctx context) {
	for _, pair := range node.Pairs {
		r.expression(pair.Key, ctx)
		r.expression(pair.Value, ctx)
	}
}

func (r *resolver) forLoop(node *ast.ForInStatement, ctx context) {
	r.expression(node.Iterable, ctx)
	local := r.enterLoop(node, node.Label, ctx)
	if node.Pattern != nil {
		r.patternTypeSyntax(node.Pattern, ctx)
		r.declarePattern(node.Pattern, declaration{kind: IterationBinding, mutable: node.PatternMutable}, local)
	} else {
		r.declare(declaration{name: node.Variable, kind: IterationBinding, mutable: node.Variable.Mutable}, local)
	}
	r.block(node.Body, local)
}

func (r *resolver) whileLoop(node *ast.WhileStatement, ctx context) {
	// A declaration in a repeated condition would create a different cell on
	// each iteration. This slice does not claim a fixed lexical identity for it.
	condition := ctx
	condition.scope = ctx.scope.fork()
	r.expression(node.Condition, condition)
	if !sameNames(ctx.scope, condition.scope) {
		r.errorAt(node.Condition.Span(), "declaration escapes a repeated while condition")
	}
	local := r.enterLoop(node, node.Label, ctx)
	if node.Pattern != nil {
		r.patternTypeSyntax(node.Pattern, ctx)
		r.declarePattern(node.Pattern, declaration{kind: IterationBinding}, local)
	}
	r.block(node.Body, local)
}

func (r *resolver) enterLoop(node ast.Statement, label ast.LoopLabel, ctx context) context {
	r.state.ids.loop++
	id := r.state.ids.loop
	ctx.scope = r.child(ctx.scope, IterationScope, ctx.scope.info.Frame)
	ctx.loops = append(ctx.loops, activeLoop{id: id, label: label})
	r.result.Loops[node] = Loop{ID: id, Scope: ctx.scope.info.ID, Label: label}
	return ctx
}

func (r *resolver) control(node ast.Statement, label ast.LoopLabel, ctx context) {
	for i := len(ctx.loops) - 1; i >= 0; i-- {
		loop := ctx.loops[i]
		if !label.Present() || label.Matches(loop.label) {
			r.result.Controls[node] = loop.id
			return
		}
	}
	r.markCandidateBoundary(ctx.scope.info.Frame)
	r.errorAt(node.Span(), "loop control target is outside the current execution boundary")
}
