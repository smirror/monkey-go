package semantic

import "monkey-go/src/ast"

func (r *resolver) recordLiteral(node *ast.RecordLiteral, ctx context) {
	r.typeSyntax(node.Type, ctx)
	for _, field := range node.Fields {
		r.expression(field.Value, ctx)
	}
}
