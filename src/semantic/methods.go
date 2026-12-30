package semantic

import "monkey-go/src/ast"

func (r *resolver) methodDeclaration(node *ast.MethodStatement, ctx context) {
	for _, param := range node.ReceiverParameters {
		r.typeSyntax(param, ctx)
	}
	r.typeSyntax(node.Receiver, ctx)
	// The checker resolves nominal identity and rejects duplicate names.
	// Capture a private closure before checking its body, just like let fn.
	id := r.declare(declaration{name: node.Binding, kind: LocalBinding, recursive: true}, ctx)
	binding := r.result.Bindings[id]
	binding.MethodName = node.Name.Literal
	r.result.Bindings[id] = binding
	r.function(node.Function, ctx)
}

// Value receiver types are not yet known here. All visible user methods
// are eager in this slice. Retain their immutable closure candidates in
// the semantic capture set; the checker selects one exact binding ID.
func (r *resolver) captureMethodCandidates(name string, ctx context) bool {
	found := false
	for _, id := range ctx.scope.root().names {
		binding := r.result.Bindings[id]
		if binding.MethodName == name {
			found = true
			r.access(binding, ctx.scope.info.Frame)
		}
	}
	return found
}
