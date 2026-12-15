package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

type templateArgument struct {
	expression ast.Expression
	identifier bool
}

func (a templateArgument) canSubstitute(shadowed bool) bool {
	return a.identifier || !shadowed
}

// substituteMacroBody preserves the context of inserted arguments and marks
// every template identifier with this expansion's context. Identifier parameters
// explicitly substitute binding positions as well as references.
func (e *macroExpander) substituteMacroBody(macro *object.Macro, arguments []ast.Expression, context *ast.SyntaxContext) *ast.BlockStatement {
	bindings := make(map[ast.Symbol]templateArgument, len(arguments))
	for i, parameter := range macro.Parameters {
		bindings[parameter.Symbol()] = templateArgument{arguments[i], parameter.IdentifierParameter}
	}
	walker := macroSyntaxWalker{
		scope: make(macroScope),
		rewrite: func(node ast.Node, scope macroScope) (ast.Node, bool) {
			e.remaining--
			if e.remaining < 0 {
				return node, false
			}
			identifier, ok := node.(*ast.Identifier)
			if !ok {
				return contextualLoopLabels(node, context), true
			}
			argument, found := bindings[identifier.Symbol()]
			if found && argument.canSubstitute(scope[identifier.Symbol()]) {
				return ast.Rewrite(argument.expression, e.copyArgument), false
			}
			return contextualIdentifier(identifier, context), false
		},
		bind: func(identifier *ast.Identifier) *ast.Identifier {
			argument, found := bindings[identifier.Symbol()]
			if !found || !argument.identifier {
				return contextualIdentifier(identifier, context)
			}
			// Argument validation guarantees the shape. Preserve declaration-only
			// metadata, particularly lazy function parameters, from the template.
			binding := cloneMacroSyntax(argument.expression).(*ast.Identifier)
			binding.ByName = identifier.ByName
			binding.Mutable = identifier.Mutable
			binding.IdentifierParameter = identifier.IdentifierParameter
			binding.Annotation = cloneTypeSyntax(identifier.Annotation)
			return binding
		},
	}
	return walker.walk(macro.Body).(*ast.BlockStatement)
}

// Charge during copying. Checking only the final result would let a small
// template double an argument at every level before the depth check runs.
func (e *macroExpander) copyArgument(n ast.Node) (ast.Node, bool) {
	e.remaining--
	return n, e.remaining >= 0
}

func contextualIdentifier(identifier *ast.Identifier, context *ast.SyntaxContext) *ast.Identifier {
	copyNode := *identifier
	copyNode.Context = context
	copyNode.Annotation = cloneTypeSyntax(identifier.Annotation)
	return &copyNode
}

func cloneMacroSyntax(node ast.Node) ast.Node {
	return ast.Rewrite(node, func(current ast.Node) (ast.Node, bool) {
		return current, true
	})
}

func cloneTypeSyntax(node *ast.TypeExpression) *ast.TypeExpression {
	if node == nil {
		return nil
	}
	return cloneMacroSyntax(node).(*ast.TypeExpression)
}
