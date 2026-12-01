package ast

import (
	"monkey-go/token"
	"strings"
)

type PatternKind uint8

const (
	WildcardPattern PatternKind = iota
	BindingPattern
	NonePattern
	SomePattern
	OkPattern
	ErrPattern
	LiteralPattern
)

// Pattern is a separate syntax tree, never a general evaluated expression.
// The literal alternative contains only parser-validated scalar syntax.
type Pattern struct {
	SourceLocation
	Token token.Token
	Kind PatternKind
	Name *Identifier
	Payload *Pattern
	Literal Expression
}

func (p *Pattern) TokenLiteral() string { return p.Token.Literal }

func (p *Pattern) String() string {
	switch p.Kind {
	case BindingPattern:
		return p.Name.String()
	case LiteralPattern:
		if text, ok := p.Literal.(*StringLiteral); ok {
			return quotePatternString(text.Value)
		}
		return p.Literal.String()
	case SomePattern, OkPattern, ErrPattern:
		return p.Token.Literal + "(" + p.Payload.String() + ")"
	default:
		return p.Token.Literal
	}
}

func quotePatternString(value string) string {
	return "\"" + strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\r", "\\r", "\t", "\\t").Replace(value) + "\""
}

func (p *Pattern) Binders() []*Identifier {
	if p.Kind == BindingPattern {
		return []*Identifier{p.Name}
	}
	if p.Payload != nil {
		return p.Payload.Binders()
	}
	return nil
}

type MatchArm struct {
	Pattern *Pattern
	Body *BlockStatement
}

type MatchExpression struct {
	SourceLocation
	Token token.Token
	Subject Expression
	Arms []MatchArm
}

func (m *MatchExpression) expressionNode() {}
func (m *MatchExpression) TokenLiteral() string { return m.Token.Literal }
func (m *MatchExpression) String() string {
	arms := make([]string, len(m.Arms))
	for i, arm := range m.Arms {
		arms[i] = arm.Pattern.String() + " => {" + arm.Body.String() + "}"
	}
	return "match " + m.Subject.String() + " {" + strings.Join(arms, ", ") + "}"
}
