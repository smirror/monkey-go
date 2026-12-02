package ast

import (
	"monkey-go/src/token"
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
	TuplePattern
)

// Pattern is a distinct syntax tree, never an evaluated expression.
type Pattern struct {
	SourceLocation
	Token   token.Token
	Kind    PatternKind
	Name    *Identifier
	Payload *Pattern
	Literal Expression // parser-validated scalar literal only
	Elements []*Pattern // positional tuple patterns
}

func (p *Pattern) TokenLiteral() string { return p.Token.Literal }

func (p *Pattern) String() string {
	switch p.Kind {
	case BindingPattern:
		return p.Name.String()
	case LiteralPattern:
		return patternLiteralString(p.Literal)
	case TuplePattern:
		return tuplePatternString(p.Elements)
	case SomePattern, OkPattern, ErrPattern:
		return p.Token.Literal + "(" + p.Payload.String() + ")"
	default:
		return p.Token.Literal
	}
}

// Binders returns the identifiers introduced by this arm pattern.
func (p *Pattern) Binders() []*Identifier {
	if p.Kind == BindingPattern {
		return []*Identifier{p.Name}
	}
	if p.Payload != nil {
		return p.Payload.Binders()
	}
	return tuplePatternBinders(p.Elements)
}

type MatchArm struct {
	Pattern *Pattern
	Body    *BlockStatement
}

type MatchExpression struct {
	SourceLocation
	Token   token.Token
	Subject Expression
	Arms    []MatchArm
}

func (m *MatchExpression) expressionNode()      {}
func (m *MatchExpression) TokenLiteral() string { return m.Token.Literal }
func (m *MatchExpression) String() string {
	arms := make([]string, len(m.Arms))
	for i, arm := range m.Arms {
		arms[i] = arm.Pattern.String() + " => {" + arm.Body.String() + "}"
	}
	return "match " + m.Subject.String() + " {" + strings.Join(arms, ", ") + "}"
}
