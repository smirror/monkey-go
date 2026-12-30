package semantic

import "monkey-go/src/ast"

func (r *resolver) destructure(node *ast.DestructureStatement, ctx context) {
	r.typeSyntax(node.Annotation, ctx)
	r.patternTypeSyntax(node.Pattern, ctx)
	// All initializer references resolve before any leaf is declared.
	r.expression(node.Value, ctx)
	r.declarePattern(node.Pattern, declaration{kind: LocalBinding, mutable: node.Mutable}, ctx)
	if node.Pattern.DuplicateBinder() != nil {
		return
	}
	r.recordDestructuredValue(node.Pattern, node.Value)
	r.recordDestructuredShape(node.Pattern, r.annotationShape(node.Annotation))
}

// Known callable shapes survive literal decomposition. Mutable leaves
// only retain modes explicitly established by the annotation.
func (r *resolver) recordDestructuredValue(pattern *ast.Pattern, value ast.Expression) {
	if pattern.Kind == ast.BindingPattern {
		r.recordSignature(r.result.Declarations[pattern.Name], r.callableSignature(value))
		return
	}
	tuple, ok := value.(*ast.TupleLiteral)
	if !ok || len(pattern.Elements) != len(tuple.Elements) {
		return
	}
	for i, element := range pattern.Elements {
		r.recordDestructuredValue(element, tuple.Elements[i])
	}
}

func (r *resolver) recordDestructuredShape(pattern *ast.Pattern, shape annotationShape) {
	if pattern.Kind == ast.BindingPattern {
		if shape.callable.known {
			r.state.signatures[r.result.Declarations[pattern.Name]] = shape.callable
		}
		return
	}
	if len(shape.tuple) != len(pattern.Elements) {
		return
	}
	for i, element := range pattern.Elements {
		r.recordDestructuredShape(element, shape.tuple[i])
	}
}
