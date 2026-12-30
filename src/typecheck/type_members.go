package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Resolve qualification once. Keep the existing type/value ambiguity rule
// and exact module export identity; the selected member decides whether
// this is a constructor, associated operation or (future) constant.
func (c *checker) typeMemberQualifier(field *ast.FieldExpression) (*ast.TypeExpression, bool) {
	if qualifier, chosen := c.moduleEnumQualifier(field); chosen {
		return qualifier, true
	}
	if c.result.Analysis.TypeMembers[field] {
		return ast.TypeQualifier(field), true
	}
	return nil, false
}
func (c *checker) typeMemberCall(node *ast.CallExpression, field *ast.FieldExpression, qualifier *ast.TypeExpression, expected *types.Type, ret *returns) *types.Type {
	if ast.BuiltinConstructor(field) == "Iterator.unfold" {
		if len(qualifier.Arguments) != 0 {
			expected = c.annotation(qualifier)
		}
		return c.builtinCall("Iterator.unfold", node, expected, ret)
	}
	if fn, ok := c.associatedMember(field, qualifier); ok {
		c.note(field, fn)
		return c.callFunction(node, fn, ret)
	}
	if target, chosen := c.numericParseMember(field, qualifier); chosen {
		return c.numericParseCall(node, field, target, ret)
	}
	if c.scalarMemberError(field, true) {
		return nil
	}
	if ast.IsTaggedQualifier(field) {
		return c.taggedMember(field, node.Arguments, expected, ret)
	}
	return c.enumMemberForType(field, qualifier, node.Arguments, expected, ret)
}
func (c *checker) numericParseCall(node *ast.CallExpression, field *ast.FieldExpression, target *types.Type, ret *returns) *types.Type {
	if target == nil || !c.arity(node, 1, 1) {
		return nil
	}
	actual := c.expression(node.Arguments[0], types.Text, ret)
	result := construct(types.Result, target, types.Text)
	c.note(field, functionType([]types.Parameter{{Type: types.Text}}, result))
	c.result.numericParseValues[field] = target
	if actual.Kind() == types.Never {
		return actual
	}
	return result
}

func (c *checker) typeMemberValue(field *ast.FieldExpression, qualifier *ast.TypeExpression, expected *types.Type, ret *returns) *types.Type {
	if ast.BuiltinConstructor(field) == "Iterator.unfold" {
		c.errorAt(field.Span(), "Iterator.unfold requires a seed and a step function")
		return nil
	}
	if typ, ok := c.associatedMember(field, qualifier); ok {
		return typ
	}
	if target, chosen := c.numericParseMember(field, qualifier); chosen {
		if target == nil {
			return nil
		}
		c.result.numericParseValues[field] = target
		return functionType([]types.Parameter{{Type: types.Text}}, construct(types.Result, target, types.Text))
	}
	if c.scalarMemberError(field, false) {
		return nil
	}
	if ast.IsTaggedQualifier(field) {
		return c.taggedMember(field, nil, expected, ret)
	}
	return c.enumMemberForType(field, qualifier, nil, expected, ret)
}

// NumericParser is the checked target for a direct or first-class T.parse.
func (r *Result) NumericParser(field *ast.FieldExpression) *types.Type {
	return r.numericParseValues[field]
}

// Primitive and defined numeric identities
// have this member. Do not intercept a user enum variant also named parse, or
// instantiate an unrelated generic nominal family merely to test a name.
func (c *checker) numericParseMember(field *ast.FieldExpression, qualifier *ast.TypeExpression) (*types.Type, bool) {
	if field.Name.Literal != "parse" {
		return nil, false
	}
	var target *types.Type
	if qualifier.Qualifier.Literal != "" {
		entry, ok := c.moduleType(qualifier)
		if !ok {
			return nil, true
		}
		target = entry.Closed
	} else {
		target = c.declaredTypes[qualifier.Token.Literal]
		if target == nil {
			target, _ = types.SourcePrimitive(qualifier.Token.Literal)
		}
	}
	if !types.RuntimeNumeric(types.ScalarBase(target)) {
		return nil, false
	}
	return c.annotation(qualifier), true
}
