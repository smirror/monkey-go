package semantic

import "monkey-go/src/ast"

func (r *resolver) recordLiteral(node *ast.RecordLiteral, ctx context) {
	for _, field := range node.Fields {
		r.expression(field.Value, ctx)
	}
}
