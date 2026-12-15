package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
	"monkey-go/src/types"
)

func (r *resolver) call(node *ast.CallExpression, ctx context) {
	var sig signature
	if r.typeCall(node, ctx) { sig=signature{known:true} } else { sig=r.resolveCallTarget(node.Function,ctx) }
	call := Call{Arguments: make([]Argument, len(node.Arguments))}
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
	name,ok:=node.Function.(*ast.Identifier)
	if !ok {return false}
	if _,value:=ctx.scope.resolve(name.Symbol()); value || r.state.builtins[name.Value]!=0 {return false}
	_,declared:=r.state.typeShapes[name.Value]
	primitive,_:=types.SourcePrimitive(name.Value)
	if !declared && !types.ScalarConversionTarget(primitive) {return false}
	r.result.TypeCalls[node]=true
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
	if !ok || len(index.TypeArguments) == 0 {
		r.expression(expr, ctx)
		return r.callableSignature(expr)
	}
	return r.bracketCallTarget(index,ctx)
}

func (r *resolver) bracketCallTarget(index *ast.IndexExpression,ctx context)signature{
	if r.memberBracket(index,ctx) {return signature{}}
	r.expression(index.Left, ctx)
	sig := r.callableSignature(index.Left)
	if index.Index == nil || r.knownUserCallable(index.Left, sig) {
		r.result.TypeApplications[index] = true
		for _,arg:=range index.TypeArguments {r.typeSyntax(arg,ctx)}
		return sig
	}
	if !sig.known && ambiguousBindingCall(index){
		r.bracketAlternatives(index,ctx)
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
