package ast

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strings"
)

// EnumVariant describes a tag with zero or more ordered payload types.
type EnumVariant struct {
	Name    token.Token
	Payload []*TypeExpression
}

type EnumStatement struct {
	SourceLocation
	Token          token.Token
	Name           token.Token
	TypeParameters []*TypeExpression
	Variants       []EnumVariant
}

func (e *EnumStatement) statementNode()       {}
func (e *EnumStatement) TokenLiteral() string { return e.Token.Literal }
func (e *EnumStatement) String() string {
	variants := make([]string, len(e.Variants))
	for i, variant := range e.Variants {
		variants[i] = variant.Name.Literal
		if len(variant.Payload) != 0 {
			variants[i] += "(" + typeStrings(variant.Payload, ", ") + ")"
		}
	}
	name := e.Name.Literal
	if len(e.TypeParameters) != 0 {
		name += "<" + typeStrings(e.TypeParameters, ", ") + ">"
	}
	return "enum " + name + " {" + strings.Join(variants, ", ") + "}"
}

// EnumLiteral is lowered executable syntax, not a separate source grammar.
// The parser represents a qualified construction as ordinary member access.
type EnumLiteral struct {
	SourceLocation
	Token    token.Token // .
	Type     *TypeExpression
	Variant  token.Token
	Elements []Expression
	Layout   *types.Type // set by checked lowering
}

func (e *EnumLiteral) expressionNode()      {}
func (e *EnumLiteral) TokenLiteral() string { return e.Token.Literal }
func (e *EnumLiteral) String() string {
	items := make([]string, len(e.Elements))
	for i, element := range e.Elements {
		items[i] = element.String()
	}
	return variantString(e.Type.String(), e.Variant.Literal, items)
}

func variantString(name, variant string, items []string) string {
	out := name + "." + variant
	if len(items) != 0 {
		out += "(" + strings.Join(items, ", ") + ")"
	}
	return out
}

func modifyEnum(node *EnumStatement, visit Modifier) *EnumStatement {
	out := *node
	if node.TypeParameters != nil {
		out.TypeParameters = modifyNodes(node.TypeParameters, visit)
	}
	out.Variants = make([]EnumVariant, len(node.Variants))
	for i, variant := range node.Variants {
		out.Variants[i] = EnumVariant{Name: variant.Name, Payload: modifyNodes(variant.Payload, visit)}
	}
	return &out
}

func modifyEnumLiteral(node *EnumLiteral, visit Modifier) *EnumLiteral {
	out := *node
	out.Type = modifyType(node.Type, visit)
	out.Elements = modifyNodes(node.Elements, visit)
	return &out
}
