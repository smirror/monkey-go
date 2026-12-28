package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
)

// Normalize once, after mode reconciliation and any bound-method rewrite.
// Keep the original expression for source locations and specialization; a
// value index is an executable operand, not a transparent type application.
func (r *Result) normalizeCalls() {
	a := r.Analysis
	for node, call := range a.Calls {
		call.Callee = r.normalizedCallee(node)
		call.Signature = r.callSignatures[node]
		call.Result = a.Types[node]
		call.Kind, call.Binding = r.callTarget(node, call)
		a.Calls[node] = call
	}
	r.callSignatures = nil // provisional signatures now live on the checked operations
}

func (r *Result) normalizedCallee(node *ast.CallExpression) ast.Expression {
	index, ok := node.Function.(*ast.IndexExpression)
	if !ok {
		return node.Function
	}
	if r.Analysis.TypeApplications[index] {
		return index.Left
	}
	// Tensor type members record the selected descriptor separately.
	if _, target := r.TensorConstructor(node); target != nil {
		return index.Left
	}
	return index
}

func (r *Result) callTarget(node *ast.CallExpression, call semantic.Call) (semantic.CallKind, semantic.BindingID) {
	a := r.Analysis
	if a.TypeCalls[node] {
		return semantic.TypeCall, 0
	}
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if id := a.References[callee].Binding; id != 0 {
			return semantic.BindingCall, id
		}
	case *ast.FieldExpression:
		return r.memberTarget(node, callee, call.Intrinsic)
	}
	return semantic.ValueCall, 0
}

func (r *Result) memberTarget(node *ast.CallExpression, field *ast.FieldExpression, intrinsic string) (semantic.CallKind, semantic.BindingID) {
	a := r.Analysis
	switch {
	case a.MethodCalls[node] != 0:
		return semantic.MethodCall, a.MethodCalls[node]
	case a.ConstraintCalls[node] != nil:
		return semantic.ConstraintCall, 0
	case a.ImportedMethodCalls[node].Signature != nil:
		return semantic.ImportedMethodCall, 0
	case a.TypeMembers[field]:
		return semantic.TypeMemberCall, r.associatedValues[field]
	case intrinsic != "":
		return semantic.IntrinsicCall, 0
	default:
		return semantic.FieldCall, 0
	}
}
