package typecheck

import "monkey-go/src/ast"

// Methods use the existing checked dispatch path. Install the completion
// marker only after every method declaration has executed.
func (l interpreterLowering) impl(node *ast.ImplStatement) *ast.BlockStatement {
	out := &ast.BlockStatement{Token: node.Token}
	ast.SetSpan(out, node.Span())
	for _, method := range node.Methods {
		out.Statements = append(out.Statements, ast.Rewrite(method, l.node).(ast.Statement))
	}
	binding := *node.Binding
	marker := &ast.LetStatement{Token: node.Token, Name: &binding,
		Value:           &ast.UnitLiteral{Token: node.Token},
		ResolvedBinding: uint64(l.result.Analysis.Declarations[node.Binding])}
	ast.SetSpan(marker, node.Span())
	out.Statements = append(out.Statements, marker)
	return out
}
