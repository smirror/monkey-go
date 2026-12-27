package ast

import "monkey-go/src/token"

// TypeStatement declares a distinct, non-generic identity over a closed base.
type TypeStatement struct {
	SourceLocation
	Token  token.Token
	Name   token.Token
	Target *TypeExpression
}

func (t *TypeStatement) statementNode()       {}
func (t *TypeStatement) TokenLiteral() string { return t.Token.Literal }
func (t *TypeStatement) String() string {
	return "type " + t.Name.Literal + " " + t.Target.String() + ";"
}

func modifyTypeStatement(node *TypeStatement, visit Modifier) *TypeStatement {
	out := *node
	out.Target = modifyType(node.Target, visit)
	return &out
}
