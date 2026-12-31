package ast

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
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
	EnumPattern
	StructPattern
)

// Pattern is a distinct syntax tree, never an evaluated expression.
type Pattern struct {
	SourceLocation
	Token        token.Token
	Kind         PatternKind
	Name         *Identifier
	Payload      *Pattern
	Literal      Expression // parser-validated scalar literal only
	Elements     []*Pattern // positional tuple or enum payload patterns
	EnumType     *TypeExpression
	Variant      token.Token
	EnumLayout   *types.Type // resolved on checked executable copy only
	StructType   *TypeExpression
	FieldNames   []token.Token // parallel to Elements
	StructLayout *types.Type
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
	case StructPattern:
		return structPatternString(p)
	case EnumPattern:
		items := make([]string, len(p.Elements))
		for i, element := range p.Elements {
			items[i] = element.String()
		}
		return variantString(p.EnumType.String(), p.Variant.Literal, items)
	case SomePattern, OkPattern, ErrPattern:
		name := p.Token.Literal
		if p.EnumType != nil {
			name = p.EnumType.String() + "." + name
		}
		return name + "(" + p.Payload.String() + ")"
	case NonePattern:
		if p.EnumType != nil {
			return p.EnumType.String() + "." + p.Token.Literal
		}
		return p.Token.Literal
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
	Guard   Expression // optional Bool after a successful pattern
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
		prefix := arm.Pattern.String()
		if arm.Guard != nil {
			prefix += " if " + arm.Guard.String()
		}
		arms[i] = prefix + " => {" + arm.Body.String() + "}"
	}
	return "match " + m.Subject.String() + " {" + strings.Join(arms, ", ") + "}"
}

func structPatternString(p *Pattern) string {
	items := make([]string, len(p.Elements))
	for i, element := range p.Elements {
		items[i] = p.FieldNames[i].Literal + ": " + element.String()
	}
	return p.StructType.String() + " {" + strings.Join(items, ", ") + "}"
}
