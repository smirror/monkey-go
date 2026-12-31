package ast

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strings"
)

type StructField struct {
	Name  token.Token
	Type  *TypeExpression
	Shape []*TypeExpression // nil for an unannotated field
}

type StructStatement struct {
	SourceLocation
	Token          token.Token
	Name           token.Token
	TypeParameters []*TypeExpression
	Fields         []StructField
}

func (s *StructStatement) statementNode()       {}
func (s *StructStatement) TokenLiteral() string { return s.Token.Literal }
func (s *StructStatement) String() string {
	fields := make([]string, len(s.Fields))
	for i, field := range s.Fields {
		fields[i] = field.Name.Literal + ": " + field.Type.String()
		if field.Shape != nil {
			fields[i] += " shape(" + typeStrings(field.Shape, ", ") + ")"
		}
	}
	name := s.Name.Literal
	if len(s.TypeParameters) != 0 {
		name += "<" + typeStrings(s.TypeParameters, ", ") + ">"
	}
	return "struct " + name + " {" + strings.Join(fields, ", ") + "}"
}

type RecordField struct {
	Name  token.Token
	Value Expression
}

type RecordLiteral struct {
	SourceLocation
	Token  token.Token
	Type   *TypeExpression
	Fields []RecordField
	Layout *types.Type // set only by checked lowering
}

func (r *RecordLiteral) expressionNode()      {}
func (r *RecordLiteral) TokenLiteral() string { return r.Token.Literal }
func (r *RecordLiteral) String() string {
	fields := make([]string, len(r.Fields))
	for i, field := range r.Fields {
		fields[i] = field.Name.Literal + ": " + field.Value.String()
	}
	return r.Type.String() + " {" + strings.Join(fields, ", ") + "}"
}

type FieldExpression struct {
	SourceLocation
	Token              token.Token
	Left               Expression
	Name               token.Token
	ImportMember       bool        // from ... import ... also selects from unchecked module export maps
	NumericParseTarget *types.Type // checked associated callable, no runtime receiver
	AssociatedOwner    types.ID    // checked imported associated member
}

func (f *FieldExpression) expressionNode()      {}
func (f *FieldExpression) TokenLiteral() string { return f.Token.Literal }
func (f *FieldExpression) String() string {
	return "(" + f.Left.String() + "." + f.Name.Literal + ")"
}
