package ast

import (
	"monkey-go/src/token"
	"strings"
)

// MatrixLiteral has a fixed nonempty rectangular shape. Elements are stored
// in source (row-major) order, rather than as nested ArrayLiteral nodes.
type MatrixLiteral struct {
	SourceLocation
	Token    token.Token
	Rows, Columns int
	Elements []Expression
}

func (m *MatrixLiteral) expressionNode() {}
func (m *MatrixLiteral) TokenLiteral() string { return m.Token.Literal }

func (m *MatrixLiteral) ValidShape() bool {
	return m.Rows > 0 && m.Columns > 0 &&
		len(m.Elements)%m.Columns == 0 && len(m.Elements)/m.Columns == m.Rows
}

func (m *MatrixLiteral) String() string {
	if !m.ValidShape() {
		return "[invalid matrix]"
	}
	rows := make([]string, m.Rows)
	for r := range rows {
		items := make([]string, m.Columns)
		for c := range items {
			items[c] = m.Elements[r*m.Columns+c].String()
		}
		rows[r] = strings.Join(items, ", ")
	}
	text := strings.Join(rows, "; ")
	if m.Rows == 1 {
		text += ";"
	}
	return "[" + text + "]"
}

// RectangularArrayLiteral converts only literal rows, preserving the
// original cell AST identities and row-major order. Callers must have
// selected Matrix in an explicit expected-type context.
func RectangularArrayLiteral(n *ArrayLiteral) (*MatrixLiteral, bool) {
	if n == nil || len(n.Elements) == 0 {
		return nil, false
	}
	m := &MatrixLiteral{Token: n.Token, Rows: len(n.Elements)}
	for i, element := range n.Elements {
		row, ok := element.(*ArrayLiteral)
		if !ok || len(row.Elements) == 0 {
			return nil, false
		}
		if i == 0 {
			m.Columns = len(row.Elements)
		} else if len(row.Elements) != m.Columns {
			return nil, false
		}
		m.Elements = append(m.Elements, row.Elements...)
	}
	SetSpan(m, n.Span())
	return m, m.ValidShape()
}
