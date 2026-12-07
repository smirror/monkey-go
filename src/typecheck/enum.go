package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *checker) enumDeclaration(node *ast.EnumStatement) *types.Type {
	if !c.typeNameAvailable(node.Name) {
		return nil
	}
	if len(node.TypeParameters) != 0 { return c.genericEnumDeclaration(node) }
	variants := make([]types.Variant, len(node.Variants))
	for i, variant := range node.Variants {
		variants[i] = types.Variant{Name: variant.Name.Literal, Payload: c.annotationArguments(variant.Payload)}
	}
	layout, err := types.NewEnum(node.Name.Literal, variants)
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
		return nil
	}
	c.declaredTypes[node.Name.Literal] = layout
	c.ownedNominals[layout.NominalIdentity()]=true
	return types.UnitType
}

func (c *checker) enumVariant(qualifier *ast.TypeExpression, variant token.Token, arity int) (*types.Type, []*types.Type) {
	return c.checkedVariant(c.annotation(qualifier), qualifier.Span(), variant, arity)
}

func (c *checker) checkedVariant(layout *types.Type, span token.Span, variant token.Token, arity int) (*types.Type, []*types.Type) {
	if layout.Kind() != types.Enum {
		c.errorAt(span, "qualified variant requires a declared enum")
		return nil, nil
	}
	_, payload, ok := layout.VariantIndex(variant.Literal)
	if !ok {
		c.errorAt(variant.Span, "unknown variant %s on %s", variant.Literal, Display(layout))
		return nil, nil
	}
	if len(payload) != arity {
		c.errorAt(variant.Span, "variant %s requires %d payload values, got %d", variant.Literal, len(payload), arity)
		return nil, nil
	}
	return layout, payload
}

// Source member syntax is resolved before typing. The field denotes a
// nominal variant, not a first-class callable or a runtime receiver.
func (c *checker) enumMember(field *ast.FieldExpression, elements []ast.Expression, expected *types.Type, ret *returns) *types.Type {
	return c.enumMemberForType(field,ast.TypeQualifier(field),elements,expected,ret)
}

func (c *checker) enumMemberForType(field *ast.FieldExpression,qualifier *ast.TypeExpression,elements []ast.Expression,expected *types.Type,ret *returns) *types.Type {
	layout, payload := c.checkedVariant(c.constructionLayout(qualifier, expected), qualifier.Span(), field.Name, len(elements))
	if layout == nil {
		return nil
	}
	c.note(field, layout)
	c.requireRuntimeLayout(field, layout)
	exits := false
	for i, element := range elements {
		actual := c.expression(element, payload[i], ret)
		exits = exits || actual.Kind() == types.Never
	}
	if exits {
		return types.NeverType
	}
	return c.solver.Resolve(layout)
}

// Qualified module type members are recognized from checked namespace
// identity, not capitalization or a fallback after a value error.
func (c *checker) moduleEnumQualifier(field *ast.FieldExpression) (*ast.TypeExpression,bool) {
	owner,qualifier:=ast.ModuleTypeQualifier(field)
	if qualifier==nil {return nil,false}
	id:=c.result.Analysis.References[owner].Binding
	namespace:=c.solver.Resolve(c.bindings[id])
	if !namespace.IsModuleNamespace() {return nil,false}
	if _,ok:=namespace.ExportedType(qualifier.Token.Literal);!ok {return nil,false}
	if index,ok:=field.Left.(*ast.IndexExpression);ok {
		if c.result.Analysis.MemberBrackets[index]==nil {return nil,false}
		if !c.chooseMemberBracket(index,true) {return nil,true}
	}
	if b:=c.result.Analysis.Bindings[id];b.Mutable || b.ByName {
		c.errorAt(owner.Span(),"type qualifier must be an immutable eager module binding")
		return nil,true
	}
	c.result.Analysis.TypeQualifiers[qualifier]=id
	c.result.Analysis.TypeMembers[field]=true
	return qualifier,true
}
