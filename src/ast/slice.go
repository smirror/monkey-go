package ast

import (
	"monkey-go/src/token"
	"strings"
)

// SliceExpression is distinct from a positional subscript and cannot form
// an assignment path. Nil bounds denote omitted endpoints, not Unit.
type SliceExpression struct {
	SourceLocation
	Token token.Token
	Left Expression
	Start Expression
	Stop Expression
}

func (s *SliceExpression) expressionNode() {}
func (s *SliceExpression) TokenLiteral() string { return s.Token.Literal }
func (s *SliceExpression) String() string {
	var out strings.Builder
	out.WriteString("(")
	out.WriteString(s.Left.String())
	out.WriteString("[")
	if s.Start != nil {
		out.WriteString(s.Start.String())
	}
	out.WriteString(":")
	if s.Stop != nil {
		out.WriteString(s.Stop.String())
	}
	out.WriteString("])")
	return out.String()
}
