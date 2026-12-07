package ast

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// FixedLiteral exists only in checked executable syntax and frozen constants.
// The source parser continues to produce the existing literal/prefix nodes.
type FixedLiteral struct {
	SourceLocation
	Token token.Token
	Descriptor *types.Type
	Integer int64
	Float float32
}

func (n *FixedLiteral) expressionNode() {}
func (n *FixedLiteral) TokenLiteral() string { return n.Token.Literal }
func (n *FixedLiteral) String() string { return n.Token.Literal }
