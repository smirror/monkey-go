package typecheck

import "monkey-go/src/ast"

func (l interpreterLowering) destructure(node *ast.DestructureStatement) *ast.DestructureStatement {
	out := *node
	out.Annotation = nil
	out.ResolvedBindings = make(map[ast.Symbol]uint64)
	for _, binder := range node.Pattern.Binders() {
		out.ResolvedBindings[binder.Symbol()] = uint64(l.result.Analysis.Declarations[binder])
	}
	return &out
}
