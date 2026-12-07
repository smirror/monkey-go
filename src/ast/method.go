package ast

import (
	"monkey-go/src/token"
	"strings"
)

// A method declares a private function with an explicit value receiver.
// Binding is a compiler-generated, unspellable lexical symbol.
type MethodStatement struct {
	SourceLocation
	Token token.Token
	Receiver *TypeExpression
	Name token.Token
	Binding *Identifier
	Function *FunctionLiteral
	ResolvedBinding uint64 // checked lowering only
}

func (m *MethodStatement) statementNode() {}
func (m *MethodStatement) TokenLiteral() string { return m.Token.Literal }
func (m *MethodStatement) String() string {
	// Reuse the ordinary function syntax, with a qualified declaration name.
	return "fn " + m.Receiver.String() + "." + m.Name.Literal + strings.TrimPrefix(m.Function.String(), "fn")
}
