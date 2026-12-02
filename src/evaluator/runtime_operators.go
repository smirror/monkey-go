package evaluator

import (
	"monkey-go/src/object"
	"monkey-go/src/token"
)

// ApplyBinary applies the same checked arithmetic/equality primitives as the
// interpreter, without evaluating syntax. Backends provide evaluated operands.
func ApplyBinary(operator string, left, right object.Object, span token.Span) object.Object {
	return withErrorSpan(evalInfixExpression(operator, left, right), span)
}

// ApplyUnary shares the existing unary value semantics with other backends.
func ApplyUnary(operator string, right object.Object, span token.Span) object.Object {
	return withErrorSpan(evalPrefixExpression(operator, right), span)
}
