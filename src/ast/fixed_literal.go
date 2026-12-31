package ast

import (
	"monkey-go/src/fixedint"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// FixedLiteral exists only in checked executable syntax and frozen constants.
// The source parser continues to produce the existing literal/prefix nodes.
type FixedLiteral struct {
	SourceLocation
	Token      token.Token
	Descriptor *types.Type
	Integer    fixedint.Value // already checked; no runtime parsing or heap backing
	Float      float32
}

func (n *FixedLiteral) expressionNode()      {}
func (n *FixedLiteral) TokenLiteral() string { return n.Token.Literal }
func (n *FixedLiteral) String() string       { return n.Token.Literal }

// WideIntegerLiteral is source syntax for a positive integer magnitude
// outside i64. Its immutable decimal representation survives AST copying.
type WideIntegerLiteral struct {
	SourceLocation
	Token     token.Token
	Magnitude string
}

func (n *WideIntegerLiteral) expressionNode()      {}
func (n *WideIntegerLiteral) TokenLiteral() string { return n.Token.Literal }
func (n *WideIntegerLiteral) String() string       { return n.Token.Literal }
