package typecheck

import "monkey-go/src/ast"

func checkedPropagation(node *ast.PropagateExpression) *ast.PropagateExpression {
	out := *node
	out.Checked = true
	return &out
}
