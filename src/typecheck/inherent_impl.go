package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
)

// Resolve the implicit owner binders before either lexical/type checking pass.
// Use accepted nominal descriptors for earlier REPL submissions and source
// declarations for the current submission. Never infer binders from a name
// appearing inside an impl body. The original parsed AST is not mutated.
func normalizeInherentImpls(program *ast.Program, previous *State) (*ast.Program, []diagnostic.Diagnostic) {
	if program == nil {
		return nil, nil
	}
	found := false
	for _, stmt := range program.Statements {
		if n, ok := stmt.(*ast.ImplStatement); ok && (n.Contract == nil || implicitImplOwner(n)) {
			found = true
			break
		}
	}
	if !found {
		return program, nil
	}
	owners := make(map[string][]string)
	if previous != nil {
		for name, typ := range previous.declaredTypes {
			if previous.ownedNominals[typ.NominalIdentity()] &&
				(name == typ.StructName() || name == typ.EnumName() || name == typ.DefinedName()) &&
				len(typ.Arguments()) == 0 {
				owners[name] = nil
			}
		}
		for name, family := range previous.genericTypes {
			if previous.ownedNominals[family.ID()] {
				params := family.Parameters()
				names := make([]string, len(params))
				for i, p := range params {
					names[i] = p.VariableName()
				}
				owners[name] = names
			}
		}
	}

	out := *program
	out.Statements = nil
	var reports []diagnostic.Diagnostic
	report := func(n ast.Node, message string) {
		reports = append(reports, diagnostic.Diagnostic{Kind: DiagnosticKind, Span: n.Span(), Message: message})
	}
	for _, stmt := range program.Statements {
		switch n := stmt.(type) {
		case *ast.StructStatement:
			owners[n.Name.Literal] = sourceParameterNames(n.TypeParameters)
		case *ast.EnumStatement:
			owners[n.Name.Literal] = sourceParameterNames(n.TypeParameters)
		case *ast.TypeAliasStatement:
			if n.Token.Literal == "type" {
				owners[n.Name.Literal] = nil
			}
		case *ast.ImplStatement:
			if n.Contract != nil {
				// The shorthand applies only to an unqualified bare local
				// generic family. Explicit conditional and concrete receiver
				// implementations retain their existing contract semantics.
				if names := owners[n.Receiver.Token.Literal]; implicitImplOwner(n) && len(names) != 0 {
					out.Statements = append(out.Statements, inheritContractOwner(n, names))
					continue
				}
				break
			}
			names, ok := owners[n.Receiver.Token.Literal]
			if !ok {
				report(n.Receiver, "inherent impl requires a previously declared local nominal type, not an alias")
				continue
			}
			for _, member := range n.Members {
				switch m := member.(type) {
				case *ast.MethodStatement:
					out.Statements = append(out.Statements, inheritMethodOwner(m, names))
				case *ast.LetStatement:
					decl := *m
					if m.Constant {
						if len(names) != 0 {
							report(m, "associated constants on generic owners are not supported yet")
							continue
						}
					} else {
						fn := *m.Value.(*ast.FunctionLiteral)
						fn.TypeParameters = append(implicitOwnerParameters(n.Receiver.Token, names), fn.TypeParameters...)
						decl.Value = &fn
					}
					out.Statements = append(out.Statements, &decl)
				default:
					report(member, "unsupported inherent impl member")
				}
			}
			// A declaration block produces Unit, not its last function value.
			unit := &ast.UnitLiteral{Token: n.Token}
			ast.SetSpan(unit, n.Span())
			end := &ast.ExpressionStatement{Token: n.Token, Expression: unit}
			ast.SetSpan(end, n.Span())
			out.Statements = append(out.Statements, end)
			continue
		}
		out.Statements = append(out.Statements, stmt)
	}
	return &out, reports
}

func sourceParameterNames(params []*ast.TypeExpression) []string {
	names := make([]string, len(params))
	for i, p := range params {
		names[i] = p.Token.Literal
	}
	return names
}

func implicitOwnerParameters(owner token.Token, names []string) []*ast.TypeExpression {
	var params []*ast.TypeExpression
	for _, name := range names {
		tok := owner
		tok.Literal = name
		param := &ast.TypeExpression{Token: tok, Form: ast.NamedType}
		ast.SetSpan(param, owner.Span)
		params = append(params, param)
	}
	return params
}

func implicitImplOwner(n *ast.ImplStatement) bool {
	return n.Receiver != nil && n.Receiver.Form == ast.NamedType &&
		n.Receiver.Qualifier.Literal == "" && len(n.Receiver.Arguments) == 0 &&
		len(n.ReceiverParameters) == 0
}

func inheritMethodOwner(m *ast.MethodStatement, names []string) *ast.MethodStatement {
	method := *m
	receiver := *m.Receiver
	method.ReceiverParameters = implicitOwnerParameters(receiver.Token, names)
	receiver.Arguments = implicitOwnerParameters(receiver.Token, names)
	method.Receiver = &receiver
	binding := *m.Binding
	binding.Value = "$method$" + receiver.String() + "." + m.Name.Literal
	binding.Token.Literal = binding.Value
	method.Binding = &binding
	return &method
}

func inheritContractOwner(n *ast.ImplStatement, names []string) *ast.ImplStatement {
	out := *n
	receiver := *n.Receiver
	receiver.Arguments = implicitOwnerParameters(receiver.Token, names)
	out.Receiver = &receiver
	out.ReceiverParameters = implicitOwnerParameters(receiver.Token, names)
	binding := *n.Binding
	binding.Value = "$impl$" + receiver.String() + ":" + n.Contract.String()
	binding.Token.Literal = binding.Value
	out.Binding = &binding
	out.Methods = make([]*ast.MethodStatement, len(n.Methods))
	for i, method := range n.Methods {
		out.Methods[i] = inheritMethodOwner(method, names)
	}
	return &out
}
