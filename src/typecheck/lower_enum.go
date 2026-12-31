package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (l interpreterLowering) enumMember(field *ast.FieldExpression, elements []ast.Expression, span token.Span) *ast.EnumLiteral {
	typ := ast.TypeQualifier(field)
	layout := l.result.Analysis.Types[field]
	if packed, ok := l.result.dynamicCoercions[field]; ok {
		layout = packed.source
	}
	out := &ast.EnumLiteral{
		Token: field.Token, Type: typ, Variant: field.Name, Elements: elements,
		Layout: layout,
	}
	ast.SetSpan(out, span)
	return out
}
