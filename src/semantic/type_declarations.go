package semantic

import "monkey-go/src/ast"

func (r *resolver) rootStatements(nodes []ast.Statement, ctx context) {
	for _, node := range nodes {
		switch decl := node.(type) {
		case *ast.TypeAliasStatement:
			r.state.typeShapes[decl.Name.Literal] = r.annotationShape(decl.Target)
		case *ast.StructStatement:
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
		case *ast.EnumStatement:
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
		case *ast.MethodStatement:
			r.methodDeclaration(decl, ctx)
		default:
			r.statement(node, ctx)
		}
	}
}
