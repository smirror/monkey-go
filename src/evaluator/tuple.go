package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func evalTupleLiteral(node *ast.TupleLiteral, env *object.Environment) object.Object {
	elements := evalExpressions(node.Elements, env)
	if len(elements) == 1 && isEvaluationExit(elements[0]) {
		return elements[0]
	}
	return &object.Tuple{Elements: elements}
}
