package typecheck

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/types"
)

// Associated declarations are immutable lexical bindings keyed by nominal
// declaration identity. For generic owners, the inherited binders precede
// function-local binders in the ordinary quantified callable.
func (c *checker) associatedDeclaration(node *ast.LetStatement, ret *returns) *types.Type {
	family := c.genericTypes[node.AssociatedType.Token.Literal]
	layout := c.associatedOwner(node, family)
	if layout == nil || !c.admitMember(node, layout) {
		return nil
	}
	if node.Constant {
		if family != nil {
			return c.ownerConstant(node, ret, family)
		}
		return c.constantDeclaration(node, ret)
	}
	fn, ok := node.Value.(*ast.FunctionLiteral)
	if !ok {
		c.errorAt(node.Span(), "associated function requires a callable declaration")
		return nil
	}
	c.warnTypedSelf(node, fn)
	typ := c.let(node, ret)
	if len(fn.TypeParameters) == 0 && typ.Kind() == types.Quantified {
		c.errorAt(node.Span(), "associated function requires a closed signature or explicit type parameters")
		return nil
	}
	return typ
}

func (c *checker) warnTypedSelf(node *ast.LetStatement, fn *ast.FunctionLiteral) {
	if len(fn.Parameters) == 0 || fn.Parameters[0].Annotation == nil {
		return
	}
	first := fn.Parameters[0]
	if first.Value != "self" || first.Context != nil {
		return
	}
	receiver := "self"
	if first.Mutable {
		receiver = "mut self"
	}
	c.result.Warnings = append(c.result.Warnings, diagnostic.Diagnostic{
		Kind: diagnostic.Warning, Span: first.Token.Span,
		Message: fmt.Sprintf("typed 'self' declares the associated function '%s.%s'. Rename the parameter and its uses to keep this call, or use '%s' without a type annotation for an instance method called as value.%s(...).",
			node.AssociatedType.Token.Literal, node.AssociatedName.Literal, receiver, node.AssociatedName.Literal),
	})
}

func (c *checker) associatedOwner(node *ast.LetStatement, family *types.Nominal) *types.Type {
	var layout *types.Type
	if family != nil {
		layout, _ = family.Apply(family.Parameters()...)
	} else {
		layout = c.annotation(node.AssociatedType)
	}
	if layout == nil {
		return nil
	}
	identity := layout.NominalIdentity()
	if identity == "" || !c.ownedNominals[identity] {
		c.errorAt(node.AssociatedType.Span(), "associated member requires a locally declared nominal type")
		return nil
	}
	if family == nil && !types.Concrete(layout) {
		c.errorAt(node.AssociatedType.Span(), "associated member requires a closed nominal type or an inherent generic owner")
		return nil
	}
	return layout
}

func (c *checker) admitMember(node *ast.LetStatement, layout *types.Type) bool {
	identity := layout.NominalIdentity()
	name := node.AssociatedName.Literal
	key := methodKey{identity, name}
	if c.associated[key] != 0 {
		c.errorAt(node.AssociatedName.Span, "duplicate associated member %s", name)
		return false
	}
	if layout.Kind() == types.Enum {
		if _, _, ok := layout.VariantIndex(name); ok {
			c.errorAt(node.AssociatedName.Span, "associated member conflicts with variant %s", name)
			return false
		}
	}
	if name == "parse" && types.RuntimeNumeric(types.ScalarBase(layout)) {
		c.errorAt(node.AssociatedName.Span, "associated member conflicts with numeric parse")
		return false
	}
	c.associated[key] = c.binding(node.Name)
	c.result.associatedOwners[node] = identity
	return true
}
