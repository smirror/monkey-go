package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (l interpreterLowering) enumMember(field *ast.FieldExpression, elements []ast.Expression, span token.Span) *ast.EnumLiteral {
	name := field.Left.(*ast.Identifier)
	typ := &ast.TypeExpression{Token: name.Token, Form: ast.NamedType}
	ast.SetSpan(typ, name.Span())
	out := &ast.EnumLiteral{
		Token: field.Token, Type: typ, Variant: field.Name, Elements: elements,
		Layout: l.result.Analysis.Types[field],
	}
	ast.SetSpan(out, span)
	return out
}
