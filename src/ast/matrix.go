package ast

import (
	"monkey-go/src/token"
	"strings"
)

// MatrixLiteral has a fixed nonempty rectangular shape. Elements are stored
// in source (row-major) order, rather than as nested ArrayLiteral nodes.
type MatrixLiteral struct {
	SourceLocation
	Token         token.Token
	Rows, Columns int
	Elements      []Expression
}

func (m *MatrixLiteral) expressionNode()      {}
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
