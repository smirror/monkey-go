package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
	"monkey-go/src/types"
)

func (r *resolver) call(node *ast.CallExpression, ctx context) {
	var sig signature
	if r.typeCall(node, ctx) {
		sig = signature{known: true}
	} else {
		sig = r.resolveCallTarget(node.Function, ctx)
	}
	call := Call{Origin: ctx.origin, Arguments: make([]Argument, len(node.Arguments))}
	for i, expr := range node.Arguments {
		mode := sig.mode(i)
		if checked := r.callModes[node]; len(checked) == len(node.Arguments) {
			mode = checked[i]
		}
		call.Arguments[i] = r.argument(expr, mode, ctx)
	}
	r.result.Calls[node] = call
}

// Bare calls retain ordinary lexical value lookup. If no value is visible,
// a declared type or a supported scalar type can name a conversion.
func (r *resolver) typeCall(node *ast.CallExpression, ctx context) bool {
	name, ok := node.Function.(*ast.Identifier)
	if !ok {
		return false
	}
	if _, value := ctx.scope.resolve(name.Symbol()); value || r.state.builtins[name.Value] != 0 {
		return false
	}
	if _, declared := r.state.typeShapes[name.Value]; !declared && name.Value != "underlying" {
		target, hint := types.SourceScalarConversion(name.Value)
		if hint != "" {
			r.errorAt(name.Span(), "%s", hint)
			return true
		}
		if target == nil {
			return false
		}
	}
	r.result.TypeCalls[node] = true
	return true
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
		// A name-based eager mode is only a provisional lexical interpretation
		// for checked member calls; it is not the receiver's calling convention.
		declared := r.captureMethodCandidates(field.Name.Literal, ctx)
		if _, intrinsic := methods.Operation(field.Name.Literal); intrinsic || declared || r.state.interfaceMethods[field.Name.Literal] {
			return signature{known: true}
		}
		return signature{}
	}
	index, ok := expr.(*ast.IndexExpression)
	if !ok {
		r.expression(expr, ctx)
		return r.callableSignature(expr)
	}
	if len(index.TypeArguments) == 0 {
		r.expression(index.Left, ctx)
		if r.callableSignature(index.Left).known {
			r.errorAt(index.Token.Span, "use <...> instead of [...] for explicit type arguments")
			return signature{}
		}
		r.subscriptCoordinates(index.Indices(), ctx)
		return signature{}
	}
	if r.memberBracket(index, ctx) {
		return signature{}
	}
	r.expression(index.Left, ctx)
	r.result.TypeApplications[index] = true
	for _, arg := range index.TypeArguments {
		r.typeSyntax(arg, ctx)
	}
	return r.callableSignature(index.Left)
}
