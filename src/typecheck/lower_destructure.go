package typecheck

import "monkey-go/src/ast"

func (l interpreterLowering) destructure(node *ast.DestructureStatement) *ast.DestructureStatement {
	out := *node
	out.Annotation = nil
	out.ResolvedBindings = l.patternBindingIDs(node.Pattern)
	return &out
}

func (l interpreterLowering) patternBindingIDs(pattern *ast.Pattern) map[ast.Symbol]uint64 {
	ids := make(map[ast.Symbol]uint64)
	for _, binder := range pattern.Binders() {
		ids[binder.Symbol()] = uint64(l.result.Analysis.Declarations[binder])
	}
	return ids
}
