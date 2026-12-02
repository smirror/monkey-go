package semantic

import "monkey-go/src/ast"

func (r *resolver) rootStatements(nodes []ast.Statement, ctx context) {
	for _, node := range nodes {
		if alias, ok := node.(*ast.TypeAliasStatement); ok {
			r.state.typeShapes[alias.Name.Literal] = r.annotationShape(alias.Target)
			continue
		}
		r.statement(node, ctx)
	}
}
