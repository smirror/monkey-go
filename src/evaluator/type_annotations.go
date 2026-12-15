package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

// Do not silently erase annotations while executing through the unchecked
// interpreter. Unannotated source keeps its existing semantics.
func unsupportedAnnotation(node *ast.TypeExpression) object.Object {
	return withErrorSpan(newError("type annotations require static checking (use --types)"), node.Span())
}

func unsupportedFunctionAnnotation(fn *ast.FunctionLiteral) object.Object {
	if len(fn.TypeParameters) != 0 {
		return unsupportedAnnotation(fn.TypeParameters[0])
	}
	for _, param := range fn.Parameters {
		if param.Annotation != nil {
			return unsupportedAnnotation(param.Annotation)
		}
	}
	if fn.ReturnType != nil {
		return unsupportedAnnotation(fn.ReturnType)
	}
	return nil
}
