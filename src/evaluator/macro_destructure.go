package evaluator

import "monkey-go/src/ast"

func (w macroSyntaxWalker) destructureStatement(node *ast.DestructureStatement) *ast.DestructureStatement {
	out := *node
	out.Value = w.expression(node.Value)
	out.Pattern = w.matchPattern(node.Pattern)
	out.Annotation = cloneTypeSyntax(node.Annotation)
	for _, name := range node.Pattern.Binders() {
		w.scope[name.Symbol()] = true
	}
	return &out
}
