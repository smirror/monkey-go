package ast

import (
	"monkey-go/src/token"
	"strings"
)

// TypeForm describes syntax, not a checked type. Names in annotations
// belong to the type namespace and are never executable identifiers.
type TypeForm uint8

const (
	NamedType TypeForm = iota
	UnionType
	FunctionType
	GroupedType
	DynamicType
	ConstraintIntersection // conjunction of named generic or dynamic bounds
	NaturalParameter       // const N binder, not a runtime binding
	NaturalLiteral         // integer in a generic argument or field shape
)

type TypeParameter struct {
	Type   *TypeExpression
	ByName bool
}

// TypeExpression is a source-located type syntax node, not an Expression.
// NamedType carries constructor arguments; UnionType carries its members;
// GroupedType has zero (Unit) or one member. FunctionType has parameters
// and an explicit result. The parser does not resolve type names or arity.
type TypeExpression struct {
	SourceLocation
	Token          token.Token
	Qualifier      token.Token // optional module namespace in a named type
	Form           TypeForm
	Shorthand      bool   // normalized constructor syntax; parser ambiguity metadata only
	TensorRank     string // canonical nonnegative rank literal; empty for dynamic rank
	Arguments      []*TypeExpression
	Parameters     []TypeParameter
	TypeParameters []*TypeExpression // quantified callable binders
	Result         *TypeExpression
	Constraint     *TypeExpression // generic parameter bound or dynamic contract
}

func (t *TypeExpression) TokenLiteral() string { return t.Token.Literal }

func (t *TypeExpression) String() string {
	switch t.Form {
	case NaturalParameter:
		return "const " + t.Token.Literal
	case UnionType:
		return typeStrings(t.Arguments, " | ")
	case ConstraintIntersection:
		return typeStrings(t.Arguments, " + ")
	case FunctionType:
		return t.functionString()
	case GroupedType:
		return "(" + typeStrings(t.Arguments, ", ") + ")"
	case DynamicType:
		if t.Constraint.Form == ConstraintIntersection {
			return "dyn (" + t.Constraint.String() + ")"
		}
		return "dyn " + t.Constraint.String()
	default:
		return t.namedString()
	}
}

func (t *TypeExpression) namedString() string {
	name := t.Token.Literal
	if t.Qualifier.Literal != "" {
		name = t.Qualifier.Literal + "." + name
	}
	if len(t.Arguments) == 0 {
		return name + annotationString(": ", t.Constraint)
	}
	return name + "<" + t.namedArguments() + ">"
}

func (t *TypeExpression) namedArguments() string {
	args := typeStrings(t.Arguments, ", ")
	if t.TensorRank != "" {
		return args + ", " + t.TensorRank
	}
	return args
}

func (t *TypeExpression) functionString() string {
	params := make([]string, len(t.Parameters))
	for i, param := range t.Parameters {
		params[i] = param.Type.String()
		if param.ByName {
			params[i] = "lazy " + params[i]
		}
	}
	prefix := "fn"
	if len(t.TypeParameters) != 0 {
		prefix += "<" + typeStrings(t.TypeParameters, ", ") + ">"
	}
	return prefix + "(" + strings.Join(params, ", ") + ") -> " + t.Result.String()
}

func typeStrings(types []*TypeExpression, separator string) string {
	names := make([]string, len(types))
	for i, typ := range types {
		names[i] = typ.String()
	}
	return strings.Join(names, separator)
}

func annotationString(prefix string, annotation *TypeExpression) string {
	if annotation == nil {
		return ""
	}
	return prefix + annotation.String()
}
