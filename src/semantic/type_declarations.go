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
		case *ast.ImplStatement:
			for _, method := range decl.Methods {
				r.methodDeclaration(method, ctx)
			}
			r.declare(declaration{name: decl.Binding, kind: LocalBinding}, ctx)
		case *ast.InterfaceStatement:
			r.state.typeShapes[decl.Name.Literal]=annotationShape{}
			for _,m:=range decl.Methods {r.state.interfaceMethods[m.Name.Literal]=true}
		default:
			r.statement(node, ctx)
		}
	}
}
