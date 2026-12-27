package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *checker) declaredAnnotation(node *ast.TypeExpression, typ *types.Type) *types.Type {
	if len(node.Arguments) != 0 {
		c.errorAt(node.Span(), "declared type %s takes no type arguments", node.Token.Literal)
	}
	return typ
}

func (c *checker) typeNameAvailable(name token.Token) bool {
	if reservedTypeName(name.Literal) || c.declaredTypes[name.Literal] != nil || c.genericTypes[name.Literal] != nil || c.interfaces[name.Literal] != nil {
		c.errorAt(name.Span, "duplicate or reserved type name %s", name.Literal)
		return false
	}
	return true
}

func (c *checker) independentType(node *ast.TypeStatement) *types.Type {
	if !c.typeNameAvailable(node.Name) {
		return nil
	}
	base := c.annotation(node.Target)
	if base == nil {
		return nil
	}
	if !types.Concrete(base) {
		c.errorAt(node.Target.Span(), "independent type requires a closed base")
		return nil
	}
	defined, err := types.NewDefined(node.Name.Literal, base)
	if err != nil {
		c.errorAt(node.Target.Span(), "%s", err.Error())
		return nil
	}
	c.ownedNominals[defined.NominalIdentity()] = true
	c.declaredTypes[node.Name.Literal] = defined
	return types.UnitType
}
