package semantic

import "monkey-go/src/ast"

// Only callable argument modes and tuple shape are needed during lexical
// resolution. Resolve alias shapes at declaration time, not by recursively
// following unchecked names: even invalid cyclic declarations cannot loop.
type annotationShape struct {
	callable signature
	tuple []annotationShape
}

func (r *resolver) annotationShape(node *ast.TypeExpression) annotationShape {
	node = ungroupAnnotation(node)
	if node == nil {
		return annotationShape{}
	}
	switch node.Form {
	case ast.FunctionType:
		return annotationShape{callable: r.functionAnnotationSignature(node)}
	case ast.NamedType:
		return r.namedAnnotationShape(node)
	default:
		return annotationShape{}
	}
}

func (r *resolver) namedAnnotationShape(node *ast.TypeExpression) annotationShape {
	if node.Qualifier.Literal != "" {return annotationShape{}}
	if len(node.Arguments) == 0 {
		return r.state.typeShapes[node.Token.Literal]
	}
	if node.Token.Literal != "Tuple" {
		return annotationShape{}
	}
	fields := make([]annotationShape, len(node.Arguments))
	for i, field := range node.Arguments {
		fields[i] = r.annotationShape(field)
	}
	return annotationShape{tuple: fields}
}
