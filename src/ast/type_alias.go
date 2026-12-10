package ast

import "monkey-go/src/token"

// TypeAliasStatement is the shared declaration syntax for transparent alias
// and independent type. Token.Literal distinguishes the two declarations.
type TypeAliasStatement struct {
	SourceLocation
	Token token.Token
	Name token.Token
	Target *TypeExpression
}

func (t *TypeAliasStatement) statementNode() {}
func (t *TypeAliasStatement) TokenLiteral() string { return t.Token.Literal }
func (t *TypeAliasStatement) String() string {
	return t.Token.Literal + " " + t.Name.Literal + " = " + t.Target.String() + ";"
}

func modifyTypeAlias(node *TypeAliasStatement, visit Modifier) *TypeAliasStatement {
	out := *node
	out.Target = modifyType(node.Target, visit)
	return &out
}
