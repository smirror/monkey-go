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
		call.Callee = node.Function
		if index, ok := node.Function.(*ast.IndexExpression); ok {
			// Tensor type members record the selected descriptor separately.
			if a.TypeApplications[index] || r.tensorZerosTargets[node] != nil || r.tensorNarrowTargets[node] != nil {
				call.Callee = index.Left
			}
		}
		call.Signature = r.callSignatures[node]
		call.Result = a.Types[node]
		call.Kind, call.Binding = r.callTarget(node, call)
		a.Calls[node] = call
	}
	r.callSignatures = nil // provisional signatures now live on the checked operations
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
		switch {
		case a.MethodCalls[node] != 0:
			return semantic.MethodCall, a.MethodCalls[node]
		case a.ConstraintCalls[node] != nil:
			return semantic.ConstraintCall, 0
		case a.ImportedMethodCalls[node].Signature != nil:
			return semantic.ImportedMethodCall, 0
		case a.TypeMembers[callee]:
			return semantic.TypeMemberCall, r.associatedValues[callee]
		case call.Intrinsic != "":
			return semantic.IntrinsicCall, 0
		default:
			return semantic.FieldCall, 0
		}
	}
	return semantic.ValueCall, 0
}
