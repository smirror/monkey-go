package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
)

func (r *resolver) call(node *ast.CallExpression, ctx context) {
	sig := r.resolveCallTarget(node.Function, ctx)
	call := Call{Arguments: make([]Argument, len(node.Arguments))}
	for i, expr := range node.Arguments {
		call.Arguments[i] = r.argument(expr, sig.mode(i), ctx)
	}
	r.result.Calls[node] = call
}

func (sig signature) mode(index int) ArgumentMode {
	if !sig.known {
		return UnresolvedMode
	}
	if index >= len(sig.modes) {
		return Eager // builtins and unmatched extra arguments evaluate eagerly
	}
	return sig.modes[index]
}

func (r *resolver) argument(expr ast.Expression, mode ArgumentMode, ctx context) Argument {
	switch mode {
	case Eager:
		r.expression(expr, ctx)
		return Argument{Mode: Eager}
	case ByName:
		return r.argumentFrame(expr, mode, DeferredFrame, ctx)
	default:
		return r.argumentFrame(expr, mode, CandidateFrame, ctx)
	}
}

// An unresolved callable's argument gets a candidate thunk frame. The
// checker must settle the evaluation mode and lower or discard this frame;
// unresolved calls are not compiler-ready. Escaping declarations or return
// in a candidate are rejected rather than assuming eager/lazy semantics.
func (r *resolver) argumentFrame(expr ast.Expression, mode ArgumentMode, kind FrameKind, ctx context) Argument {
	local := r.enterFrame(ctx, kind, ArgumentScope)
	r.expression(expr, local)
	return Argument{Mode: mode, Frame: local.scope.info.Frame}
}

func (r *resolver) resolveCallTarget(expr ast.Expression, ctx context) signature {
	if field, ok := expr.(*ast.FieldExpression); ok {
		if r.member(field, ctx) {
			return signature{known: true}
		}
		declared := r.captureMethodCandidates(field.Name.Literal, ctx)
		if _, intrinsic := methods.Operation(field.Name.Literal); intrinsic || declared || r.state.interfaceMethods[field.Name.Literal] {
			return signature{known: true}
		}
		return signature{}
	}
	index, ok := expr.(*ast.IndexExpression)
	if !ok || len(index.TypeArguments) == 0 {
		r.expression(expr, ctx)
		return r.callableSignature(expr)
	}
	r.expression(index.Left, ctx)
	sig := r.callableSignature(index.Left)
	if index.Index == nil || r.knownUserCallable(index.Left, sig) {
		r.result.TypeApplications[index] = true
		return sig
	}
	r.subscriptCoordinates(index.Indices(), ctx)
	return signature{}
}

func (r *resolver) knownUserCallable(expr ast.Expression, sig signature) bool {
	name, ok := expr.(*ast.Identifier)
	if !ok || !sig.known {
		return false
	}
	binding := r.result.Bindings[r.result.References[name].Binding]
	return binding.Kind != BuiltinBinding
}
