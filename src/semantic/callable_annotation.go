package semantic

import "monkey-go/src/ast"

// An annotated callable has fixed argument modes even in a mutable cell.
// In unchecked execution annotations are rejected; in typed execution the
// checker verifies the value against this signature before evaluation.
func (r *resolver) recordAnnotatedSignature(id BindingID, node *ast.TypeExpression) {
	if sig := annotationSignature(node); sig.known {
		r.state.signatures[id] = sig
	}
}

func annotationSignature(node *ast.TypeExpression) signature {
	node = ungroupAnnotation(node)
	if node == nil || node.Form != ast.FunctionType {
		return signature{}
	}
	modes := make([]ArgumentMode, len(node.Parameters))
	for i, param := range node.Parameters {
		if param.ByName {
			modes[i] = ByName
		}
	}
	return signature{known: true, modes: modes}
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
