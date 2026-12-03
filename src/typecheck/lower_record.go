package typecheck

import "monkey-go/src/ast"

func (l interpreterLowering) recordLiteral(node *ast.RecordLiteral) *ast.RecordLiteral {
	out := *node
	out.Layout = l.result.Analysis.Types[node.Type]
	return &out
}
