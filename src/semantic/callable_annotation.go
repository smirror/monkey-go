package semantic

import "monkey-go/src/ast"

// An annotated callable has fixed argument modes even in a mutable cell.
// In unchecked execution annotations are rejected; in typed execution the
// checker verifies the value against this signature before evaluation.
func (r *resolver) recordAnnotatedSignature(id BindingID, node *ast.TypeExpression) {
	if sig := r.annotationSignature(node); sig.known {
		r.state.signatures[id] = sig
	}
}

func (r *resolver) annotationSignature(node *ast.TypeExpression) signature {
	return r.annotationShape(node).callable
}

func (r *resolver) functionAnnotationSignature(node *ast.TypeExpression) signature {
	modes := make([]ArgumentMode, len(node.Parameters))
	for i, param := range node.Parameters {
		if param.ByName {
			modes[i] = ByName
		}
	}
	return r.signatureWithResult(modes, node.Result)
}

func ungroupAnnotation(node *ast.TypeExpression) *ast.TypeExpression {
	for node != nil && node.Form == ast.GroupedType {
		if len(node.Arguments) != 1 {
			return nil
		}
		node = node.Arguments[0]
	}
	return node
}


// Carry only callable shape information actually supplied by an annotation.
// Do not guess a result signature for arbitrary expressions or builtin calls.
func (r *resolver) signatureWithResult(modes []ArgumentMode, result *ast.TypeExpression) signature {
	sig := signature{known: true, modes: modes}
	if nested := r.annotationSignature(result); nested.known {
		sig.result = &nested
	}
	return sig
}

func (sig signature) returnedCallable() signature {
	if sig.result != nil {
		return *sig.result
	}
	return signature{}
}
