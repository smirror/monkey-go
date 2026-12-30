package semantic

import "monkey-go/src/ast"

func (r *resolver) propagation(node *ast.PropagateExpression, ctx context) {
	frame := r.result.Frames[ctx.scope.info.Frame]
	if ctx.function != nil && ctx.function.DeferBody {
		r.errorAt(node.Span(), "failure propagation is not allowed in a defer block")
	} else if frame.Kind != FunctionFrame {
		r.markCandidateBoundary(frame.ID)
		r.errorAt(node.Span(), "failure propagation requires a function boundary; deferred or unresolved arguments are not supported")
	}
	r.expression(node.Operand, ctx)
}
