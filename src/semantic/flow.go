package semantic

import (
	"cmp"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"slices"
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

// HashMap pairs have unspecified evaluation order. Reject declarations that
// leak outside a pair rather than resolving another pair to an arbitrary cell.
func (r *resolver) hashMap(node *ast.HashMapLiteral, ctx context) {
	for _, key := range sortedKeys(node) {
		pair := ctx
		pair.scope = ctx.scope.fork()
		r.expression(key, pair)
		r.expression(node.Pairs[key], pair)
		if !sameNames(ctx.scope, pair.scope) {
			r.errorAt(key.Span(), "declaration escapes an unordered HashMap pair")
		}
	}
}

func sortedKeys(node *ast.HashMapLiteral) []ast.Expression {
	keys := make([]ast.Expression, 0, len(node.Pairs))
	for key := range node.Pairs {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(left, right ast.Expression) int {
		if order := compareSpans(left.Span(), right.Span()); order != 0 {
			return order
		}
		return compareSpans(node.Pairs[left].Span(), node.Pairs[right].Span())
	})
	return keys
}

func compareSpans(left, right token.Span) int {
	if order := cmp.Compare(sourceName(left), sourceName(right)); order != 0 {
		return order
	}
	if order := cmp.Compare(left.Start.Offset, right.Start.Offset); order != 0 {
		return order
	}
	return cmp.Compare(left.End.Offset, right.End.Offset)
}

func sourceName(span token.Span) string {
	if span.Source == nil {
		return ""
	}
	return span.Source.Name
}

func (r *resolver) forLoop(node *ast.ForInStatement, ctx context) {
	r.expression(node.Iterable, ctx)
	local := r.enterLoop(node, node.Label, ctx)
	r.declare(declaration{name: node.Variable, kind: IterationBinding, mutable: node.Variable.Mutable}, local)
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
	r.block(node.Body, r.enterLoop(node, node.Label, ctx))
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
