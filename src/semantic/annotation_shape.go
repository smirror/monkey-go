package semantic

import "monkey-go/src/ast"

// Lexical resolution needs only callable argument modes and tuple shape.
// Independent types do not inherit the shape of their base.
type annotationShape struct {
	callable signature
	tuple    []annotationShape
}

func (r *resolver) annotationShape(node *ast.TypeExpression) annotationShape {
	node = ungroupAnnotation(node)
	if node == nil {
		return annotationShape{}
	}
	switch node.Form {
	case ast.FunctionType:
		return annotationShape{callable: r.callableAnnotation(node)}
	case ast.NamedType:
		if node.Qualifier.Literal == "" && node.Token.Literal == "Tuple" {
			fields := make([]annotationShape, len(node.Arguments))
			for i, field := range node.Arguments {
				fields[i] = r.annotationShape(field)
			}
			return annotationShape{tuple: fields}
		}
	}
	return annotationShape{}
}

func (r *resolver) callableAnnotation(node *ast.TypeExpression) signature {
	modes := make([]ArgumentMode, len(node.Parameters))
	for i, p := range node.Parameters {
		if p.ByName {
			modes[i] = ByName
		}
	}
	sig := signature{known: true, modes: modes}
	if result := r.annotationShape(node.Result).callable; result.known {
		sig.result = &result
	}
	return sig
}
