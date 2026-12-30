package ast

import (
	"monkey-go/src/token"
	"strings"
)

type TupleLiteral struct {
	SourceLocation
	Token         token.Token
	Elements      []Expression
	ModuleExports bool // synthetic final tuple in a checked module only
}

func (t *TupleLiteral) expressionNode()      {}
func (t *TupleLiteral) TokenLiteral() string { return t.Token.Literal }
func (t *TupleLiteral) String() string {
	items := make([]string, len(t.Elements))
	for i, element := range t.Elements {
		items[i] = element.String()
	}
	body := strings.Join(items, ", ")
	if len(items) == 1 {
		body += ","
	}
	return "(" + body + ")"
}
