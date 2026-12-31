package ast

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strings"
)

// A method declares a private function with an explicit value receiver.
// Binding is a compiler-generated, unspellable lexical symbol.
type MethodStatement struct {
	SourceLocation
	Token              token.Token
	Receiver           *TypeExpression
	ReceiverParameters []*TypeExpression // receiver binders, separate from method binders
	Name               token.Token
	Binding            *Identifier
	Function           *FunctionLiteral
	ResolvedBinding    uint64      // checked lowering only
	ReceiverLayout     *types.Type // checked nominal dispatch identity
}

func (m *MethodStatement) statementNode()       {}
func (m *MethodStatement) TokenLiteral() string { return m.Token.Literal }
func (m *MethodStatement) String() string {
	// Reuse the ordinary function syntax, with a qualified declaration name.
	prefix := "method"
	if len(m.ReceiverParameters) > 0 {
		prefix += "<" + typeStrings(m.ReceiverParameters, ", ") + ">"
	}
	return prefix + " " + m.Receiver.String() + "." + m.Name.Literal + strings.TrimPrefix(m.Function.String(), "fn")
}
