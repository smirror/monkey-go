package evaluator

import "monkey-go/src/ast"

// Labels occupy a separate namespace and are not expression/ident parameter
// substitutions. Only introduced syntax gets this expansion context. Caller
// arguments, inserted without descending, retain their original loop targets.
func contextualLoopLabels(node ast.Node, context *ast.SyntaxContext) ast.Node {
	switch node := node.(type) {
	case *ast.ForInStatement:
		copyNode := *node
		copyNode.Label = node.Label.InContext(context)
		return &copyNode
	case *ast.WhileStatement:
		copyNode := *node
		copyNode.Label = node.Label.InContext(context)
		return &copyNode
	case *ast.BreakStatement:
		copyNode := *node
		copyNode.Label = node.Label.InContext(context)
		return &copyNode
	case *ast.ContinueStatement:
		copyNode := *node
		copyNode.Label = node.Label.InContext(context)
		return &copyNode
	default:
		return node
	}
}
