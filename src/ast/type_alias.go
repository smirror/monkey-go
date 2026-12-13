package ast

import "monkey-go/src/token"

// TypeAliasStatement is the shared declaration syntax for transparent alias
// and independent type. Token.Literal distinguishes the two declarations.
type TypeAliasStatement struct {
	SourceLocation
	Token token.Token
	Name token.Token
	TypeParameters []*TypeExpression
	Target *TypeExpression
}

func (t *TypeAliasStatement) statementNode() {}
func (t *TypeAliasStatement) TokenLiteral() string { return t.Token.Literal }
func (t *TypeAliasStatement) String() string {
	name := t.Name.Literal
	if len(t.TypeParameters) != 0 { name += "[" + typeStrings(t.TypeParameters, ", ") + "]" }
	return t.Token.Literal + " " + name + " = " + t.Target.String() + ";"
}

func modifyTypeAlias(node *TypeAliasStatement, visit Modifier) *TypeAliasStatement {
	out := *node
	if node.TypeParameters != nil { out.TypeParameters = modifyNodes(node.TypeParameters, visit) }
	out.Target = modifyType(node.Target, visit)
	return &out
}
