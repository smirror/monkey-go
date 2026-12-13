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
	if reservedTypeName(name.Literal) || c.declaredTypes[name.Literal] != nil || c.genericTypes[name.Literal] != nil || c.genericAliases[name.Literal].target != nil || c.interfaces[name.Literal]!=nil {
		c.errorAt(name.Span, "duplicate or reserved type name %s", name.Literal)
		return false
	}
	return true
}

func (c *checker) typeAlias(node *ast.TypeAliasStatement) *types.Type {
	if !c.typeNameAvailable(node.Name) {
		return nil
	}
	if len(node.TypeParameters) != 0 { return c.genericAliasDeclaration(node) }
	typ := c.annotation(node.Target)
	if typ == nil {
		return nil
	}
	if !types.Concrete(typ) {
		c.errorAt(node.Target.Span(), "type alias must name a closed type")
		return nil
	}
	if node.Token.Literal=="type" {
		defined,err:=types.NewDefined(node.Name.Literal,typ)
		if err!=nil{c.errorAt(node.Target.Span(),"%s",err.Error());return nil}
		typ=defined
		c.ownedNominals[typ.NominalIdentity()]=true
	}
	c.declaredTypes[node.Name.Literal] = typ
	return types.UnitType
}
