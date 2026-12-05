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
	return types.UnitType
}

func (c *checker) enumVariant(qualifier *ast.TypeExpression, variant token.Token, arity int) (*types.Type, []*types.Type) {
	layout := c.annotation(qualifier)
	if layout.Kind() != types.Enum {
		c.errorAt(qualifier.Span(), "qualified variant requires a declared enum")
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

func (c *checker) enumLiteral(node *ast.EnumLiteral, ret *returns) *types.Type {
	layout, payload := c.enumVariant(node.Type, node.Variant, len(node.Elements))
	if layout == nil {
		return nil
	}
	exits := false
	for i, element := range node.Elements {
		actual := c.expression(element, payload[i], ret)
		exits = exits || actual.Kind() == types.Never
	}
	if exits {
		return types.NeverType
	}
	return layout
}
