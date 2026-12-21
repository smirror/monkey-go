package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) memberBracketCall(node *ast.CallExpression, index *ast.IndexExpression, ret *returns) *types.Type {
	field := index.Left.(*ast.FieldExpression)
	if c.tensorZerosMember(field) {
		return c.tensorZerosCall(node, index, ret)
	}
	if c.tensorNarrowMember(field) {
		return c.tensorNarrowCall(node, index, ret)
	}
	if qualifier, chosen := c.typeMemberQualifier(field); chosen {
		if typ, ok := c.associatedMember(field, qualifier); ok {
			if typ == nil {
				return nil
			}
			fn := c.specializeScheme(index, schemeFromQuantified(typ), false)
			if fn == nil {
				return nil
			}
			c.result.Analysis.TypeApplications[index] = true
			c.note(index, fn)
			return c.callFunction(node, fn, ret)
		}
	}
	owner := c.expression(field.Left, nil, ret)
	if owner.Kind() == types.Never || owner == nil {
		return owner
	}
	if id, method := c.lookupMethod(owner, field.Name.Literal); id != 0 || method.Signature != nil {
		if id != 0 {
			return c.userMethodCall(node, field, owner, id, index, ret)
		}
		return c.importedMethodCall(node, field, owner, method, index, ret)
	}
	_, receiver, present := owner.FieldIndex(field.Name.Literal)
	if !present {
		c.errorAt(field.Name.Span, "unknown field %s on %s", field.Name.Literal, Display(owner))
		return nil
	}
	c.note(field, receiver)
	if receiver.Kind() == types.Function || receiver.Kind() == types.Quantified {
		fn := c.specializeScheme(index, schemeFromQuantified(receiver), false)
		if fn == nil {
			return nil
		}
		c.result.Analysis.TypeApplications[index] = true
		c.note(index, fn)
		return c.callFunction(node, fn, ret)
	}
	c.errorAt(index.Span(), "type-only arguments require a generic call or declared type member")
	return nil
}
