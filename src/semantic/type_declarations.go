package semantic

import "monkey-go/src/ast"

func (r *resolver) rootStatements(nodes []ast.Statement, ctx context) {
	groupEnd:=0
	for i, node := range nodes {
		if end,decls:=ast.NominalForwardGroup(nodes,i);i>=groupEnd&&len(decls)!=0{
			groupEnd=end
			for _,decl:=range decls{
				switch n:=decl.(type){
				case *ast.StructStatement:r.state.typeShapes[n.Name.Literal]=annotationShape{}
				case *ast.EnumStatement:r.state.typeShapes[n.Name.Literal]=annotationShape{}
				}
			}
			aliases,cycle:=ast.OrderForwardAliases(decls)
			if cycle!=nil{r.errorAt(cycle.Span(),"cyclic transparent alias dependency: %s",cycle.Name.Literal)}
			for _,n:=range aliases{r.state.typeShapes[n.Name.Literal]=r.annotationShape(n.Target)}
		}
		switch decl := node.(type) {
		case *ast.TypeAliasStatement:
			r.typeSyntax(decl.Target,ctx)
			if decl.Token.Literal=="type" {
				r.state.typeShapes[decl.Name.Literal]=annotationShape{}
			}else if i>=groupEnd{
				r.state.typeShapes[decl.Name.Literal] = r.annotationShape(decl.Target)
			}
		case *ast.StructStatement:
			for _,param:=range decl.TypeParameters {r.typeSyntax(param,ctx)}
			for _,field:=range decl.Fields {r.typeSyntax(field.Type,ctx)}
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
		case *ast.EnumStatement:
			for _,param:=range decl.TypeParameters {r.typeSyntax(param,ctx)}
			for _,variant:=range decl.Variants {for _,typ:=range variant.Payload {r.typeSyntax(typ,ctx)}}
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
		case *ast.MethodStatement:
			r.methodDeclaration(decl, ctx)
		case *ast.ImplStatement:
			if decl.Contract == nil {
				r.errorAt(decl.Span(), "inherent impl requires checked normalization")
				continue
			}
			for _,param:=range decl.ReceiverParameters{r.typeSyntax(param,ctx)}
			r.typeSyntax(decl.Receiver,ctx)
			r.typeSyntax(decl.Contract,ctx)
			for _, method := range decl.Methods {
				r.methodDeclaration(method, ctx)
			}
			r.declare(declaration{name: decl.Binding, kind: LocalBinding}, ctx)
		case *ast.InterfaceStatement:
			r.state.typeShapes[decl.Name.Literal]=annotationShape{}
			for _,m:=range decl.Methods {r.typeSyntax(m.Signature,ctx);r.state.interfaceMethods[m.Name.Literal]=true}
		default:
			r.statement(node, ctx)
			if binding,ok:=node.(*ast.LetStatement);ok && !binding.Mutable && !binding.Constant && r.isModuleImport(binding.Value) {
				r.result.RootModuleImports[binding]=true
			}
		}
	}
}
