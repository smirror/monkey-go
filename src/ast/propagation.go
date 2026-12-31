package ast

import "monkey-go/src/token"

// PropagateExpression returns a successful payload or exits its checked
// function boundary with the original recoverable failure.
type PropagateExpression struct {
	SourceLocation
	Token   token.Token
	Operand Expression
	Checked bool // set only by successful interpreter lowering
}

func (p *PropagateExpression) expressionNode()      {}
func (p *PropagateExpression) TokenLiteral() string { return p.Token.Literal }
func (p *PropagateExpression) String() string       { return "(" + p.Operand.String() + "?)" }

func modifyPropagation(node *PropagateExpression, visit Modifier) *PropagateExpression {
	out := *node
	out.Operand = modifyExpression(node.Operand, visit)
	return &out
}
