package semantic

import "monkey-go/src/ast"

func (r *resolver) rootStatements(nodes []ast.Statement, ctx context) {
	groupStart, groupEnd := 0, 0
	var pending []*ast.TypeExpression
	var functionsEnd int
	for i, node := range nodes {
		if i < functionsEnd {
			continue
		}
		if i == groupEnd {
			r.finishForwardQualifiers(nodes[groupStart:groupEnd], pending)
			pending = nil
		}
		if count := r.functionGroup(nodes[i:], ctx); count != 0 {
			functionsEnd = i + count
			continue
		}
		if end, decls := ast.NominalForwardGroup(nodes, i); i >= groupEnd && len(decls) != 0 {
			groupStart, groupEnd = i, end
			for _, decl := range decls {
				switch n := decl.(type) {
				case *ast.StructStatement:
					r.state.typeShapes[n.Name.Literal] = annotationShape{}
				case *ast.EnumStatement:
					r.state.typeShapes[n.Name.Literal] = annotationShape{}
				}
			}
		}
		resolveType := func(t *ast.TypeExpression) {
			if i < groupEnd {
				r.typeSyntaxForward(t, ctx, &pending)
			} else {
				r.typeSyntax(t, ctx)
			}
		}
		switch decl := node.(type) {
		case *ast.TypeStatement:
			resolveType(decl.Target)
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
		case *ast.StructStatement:
			for _, param := range decl.TypeParameters {
				r.typeSyntax(param, ctx)
			}
			for _, field := range decl.Fields {
				resolveType(field.Type)
			}
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
		case *ast.EnumStatement:
			for _, param := range decl.TypeParameters {
				r.typeSyntax(param, ctx)
			}
			for _, variant := range decl.Variants {
				for _, typ := range variant.Payload {
					resolveType(typ)
				}
			}
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
		case *ast.MethodStatement:
			r.methodDeclaration(decl, ctx)
		case *ast.ImplStatement:
			if decl.Contract == nil {
				r.errorAt(decl.Span(), "inherent impl requires checked normalization")
				continue
			}
			for _, param := range decl.ReceiverParameters {
				r.typeSyntax(param, ctx)
			}
			r.typeSyntax(decl.Receiver, ctx)
			r.typeSyntax(decl.Contract, ctx)
			for _, method := range decl.Methods {
				r.methodDeclaration(method, ctx)
			}
			r.declare(declaration{name: decl.Binding, kind: LocalBinding}, ctx)
		case *ast.InterfaceStatement:
			r.state.typeShapes[decl.Name.Literal] = annotationShape{}
			for _, part := range decl.Embedded {
				r.typeSyntax(part, ctx)
			}
			for _, m := range decl.Methods {
				r.typeSyntax(m.Signature, ctx)
				r.state.interfaceMethods[m.Name.Literal] = true
			}
		default:
			r.statement(node, ctx)
			if binding, ok := node.(*ast.LetStatement); ok && !binding.Mutable && !binding.Constant && r.isModuleImport(binding.Value) {
				r.result.RootModuleImports[binding] = true
			}
		}
	}
	r.finishForwardQualifiers(nodes[groupStart:groupEnd], pending)
}

// Only missing type qualifiers in declaration syntax may use a unique
// later direct immutable import. Value lookup never sees these bindings.
func (r *resolver) finishForwardQualifiers(nodes []ast.Statement, pending []*ast.TypeExpression) {
	if len(pending) == 0 {
		return
	}
	ids := make(map[string]BindingID)
	for _, stmt := range nodes {
		n, ok := stmt.(*ast.LetStatement)
		if !ok || !ast.ForwardImport(n) || !r.result.RootModuleImports[n] {
			continue
		}
		name := n.Name.Value
		if _, exists := ids[name]; exists {
			ids[name] = 0
		} else {
			ids[name] = r.result.Declarations[n.Name]
		}
	}
	for _, typ := range pending {
		id, exists := ids[typ.Qualifier.Literal]
		if id != 0 {
			r.result.TypeQualifiers[typ] = id
			continue
		}
		if exists {
			r.errorAt(typ.Qualifier.Span, "ambiguous forward module qualifier %s", typ.Qualifier.Literal)
		} else {
			r.errorAt(typ.Qualifier.Span, "identifier not found: %s", typ.Qualifier.Literal)
		}
	}
}
