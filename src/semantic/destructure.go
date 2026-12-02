package semantic

import "monkey-go/src/ast"

func (r *resolver) destructure(node *ast.DestructureStatement, ctx context) {
	// All initializer references resolve before any leaf is declared.
	r.expression(node.Value, ctx)
	r.declarePattern(node.Pattern, declaration{kind: LocalBinding, mutable: node.Mutable}, ctx)
	if node.Pattern.DuplicateBinder() != nil {
		return
	}
	r.recordDestructuredValue(node.Pattern, node.Value)
	r.recordDestructuredAnnotation(node.Pattern, node.Annotation)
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

func (r *resolver) recordDestructuredAnnotation(pattern *ast.Pattern, annotation *ast.TypeExpression) {
	if pattern.Kind == ast.BindingPattern {
		r.recordAnnotatedSignature(r.result.Declarations[pattern.Name], annotation)
		return
	}
	annotation = ungroupAnnotation(annotation)
	if !tupleAnnotationMatches(pattern, annotation) {
		return
	}
	for i, element := range pattern.Elements {
		r.recordDestructuredAnnotation(element, annotation.Arguments[i])
	}
}

func tupleAnnotationMatches(pattern *ast.Pattern, annotation *ast.TypeExpression) bool {
	if annotation == nil || annotation.Form != ast.NamedType {
		return false
	}
	return annotation.Token.Literal == "Tuple" && len(annotation.Arguments) == len(pattern.Elements)
}
