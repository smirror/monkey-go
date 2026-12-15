package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
)

var compoundOperators = map[string]string{
	token.PLUS_ASSIGN:     token.PLUS,
	token.MINUS_ASSIGN:    token.MINUS,
	token.ASTERISK_ASSIGN: token.ASTERISK,
	token.SLASH_ASSIGN:    token.SLASH,
	token.MODULO_ASSIGN:   token.MODULO,
}

func forceBinding(value object.Object) object.Object {
	if deferred, ok := value.(*deferredArgument); ok {
		return deferred.force()
	}
	return value
}

// Resolve the target before evaluating the RHS, then capture its old value.
// Updating the binding rather than resolving the name again prevents an RHS
// declaration from accidentally redirecting the assignment to a new slot.
func evalCompoundAssignment(node *ast.InfixExpression, env *object.Environment) object.Object {
	path := ast.AssignmentPathOf(node.Left)
	if len(path.Steps) != 0 {
		return evalPathAssignment(node, path, env)
	}
	binding, failure := resolveAssignment(node.Left, env)
	if failure != nil {
		return failure
	}
	return updateCompoundBinding(node, env, binding)
}

// Validate the target before evaluating RHS effects or forcing lazy values.
func resolveAssignment(left ast.Expression, env *object.Environment) (object.Binding, object.Object) {
	ident, ok := assignmentIdentifier(left)
	if !ok {
		return object.Binding{}, newError("left side of assignment must be an identifier")
	}
	binding, ok := env.ResolveBinding(ident.Symbol())
	if !ok {
		return binding, withErrorSpan(newError("identifier not found: %s", ident.Value), ident.Span())
	}
	if !binding.Mutable() {
		return binding, withErrorSpan(newError("cannot assign to immutable binding: %s", ident.Value), ident.Span())
	}
	return binding, nil
}

func updateCompoundBinding(node *ast.InfixExpression, env *object.Environment, binding object.Binding) object.Object {
	left := forceBinding(binding.Value())
	if isEvaluationExit(left) {
		return left
	}
	right := eval(node.Right, env)
	if isEvaluationExit(right) {
		return right
	}
	result := evalInfixExpression(compoundOperators[node.Operator], left, right)
	if isEvaluationExit(result) {
		return result
	}
	return binding.Set(result)
}
