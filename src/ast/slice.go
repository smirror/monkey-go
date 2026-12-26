package ast

import (
	"monkey-go/src/token"
	"strings"
)

// A present range may omit either or both endpoints.
type SliceRange struct{ Start, Stop Expression }

// SliceExpression cannot form an assignment path. Columns is present only
// for two-axis syntax, including the fully open m[:, :].
type SliceExpression struct {
	SourceLocation
	Token   token.Token
	Left    Expression
	Start   Expression
	Stop    Expression
	Columns *SliceRange
}

func (s *SliceExpression) expressionNode()      {}
func (s *SliceExpression) TokenLiteral() string { return s.Token.Literal }

func (s *SliceExpression) Bounds() []Expression {
	if s.Columns != nil {
		return []Expression{s.Start, s.Stop, s.Columns.Start, s.Columns.Stop}
	}
	return []Expression{s.Start, s.Stop}
}

func modifySlice(n *SliceExpression, visit Modifier) *SliceExpression {
	out := *n
	out.Left = modifyExpression(n.Left, visit)
	out.Start = modifyExpression(n.Start, visit)
	out.Stop = modifyExpression(n.Stop, visit)
	if cols := n.Columns; cols != nil {
		out.Columns = &SliceRange{Start: modifyExpression(cols.Start, visit), Stop: modifyExpression(cols.Stop, visit)}
	}
	return &out
}

func (s *SliceExpression) Indexed() bool {
	_, ok := s.Left.(*IndexExpression)
	return ok
}

func (s *SliceExpression) String() string {
	var out strings.Builder
	out.WriteString("(")
	out.WriteString(s.Left.String())
	out.WriteString("[")
	for i, bound := range s.Bounds() {
		if i == 2 {
			out.WriteString(", ")
		}
		if i%2 == 1 {
			out.WriteString(":")
		}
		if bound != nil {
			out.WriteString(bound.String())
		}
	}
	out.WriteString("])")
	return out.String()
}
