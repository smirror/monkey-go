package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) taggedMember(field *ast.FieldExpression, args []ast.Expression, expected *types.Type, ret *returns) *types.Type {
	tag := ast.TaggedConstructor(field)
	if tag == "" {
		c.errorAt(field.Span(), "unknown Option/Result tag %s", field.Name.Literal)
		return nil
	}
	qualifier := ast.TypeQualifier(field)
	var explicit *types.Type
	if len(qualifier.Arguments) != 0 {
		explicit = c.annotation(qualifier)
		if explicit == nil {
			return nil
		}
		expected = explicit
	}
	node := &ast.CallExpression{Token: field.Token, Function: field, Arguments: args}
	ast.SetSpan(node, field.Span())
	rule := builtinArities[tag]
	if !c.arity(node, rule.min, rule.max) {
		return nil
	}
	value := c.taggedBuiltin(&builtinInvocation{name: tag, node: node, expected: expected, ret: ret, args: make([]*types.Type, len(args))})
	if explicit != nil && tag != "none" {
		if !c.require(value, explicit, field.Span()) {
			return nil
		}
		value = explicit
	}
	c.note(field, value)
	return value
}
