package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

type genericReservation struct {
	decl   *types.Nominal
	params []*types.Type
}

func (c *checker) reserveGeneric(group *types.GenericNominalGroup, name token.Token, kind types.Kind, syntax []*ast.TypeExpression, names map[string]bool) genericReservation {
	for _, param := range syntax {
		if names[param.Token.Literal] {
			c.errorAt(param.Span(), "type parameter %s cannot shadow a declared type", param.Token.Literal)
			return genericReservation{}
		}
	}
	restore := c.enterTypeParameterScope()
	params := c.nominalParameters(syntax)
	restore()
	if len(params) != len(syntax) {
		return genericReservation{}
	}
	decl, err := group.Reserve(name.Literal, kind, params)
	if err != nil {
		c.errorAt(name.Span, "%s", err)
		return genericReservation{}
	}
	c.genericTypes[name.Literal] = decl
	c.ownedNominals[decl.ID()] = true
	return genericReservation{decl, params}
}

func (c *checker) defineGenericReservation(group *types.GenericNominalGroup, stmt ast.Statement, r genericReservation) {
	restore := c.enterTypeParameterScope()
	defer restore()
	for _, p := range r.params {
		c.typeNames[p.VariableName()] = p
		c.activeRigids[p.ID()] = true
	}
	var err error
	switch n := stmt.(type) {
	case *ast.StructStatement:
		err = group.DefineStruct(r.decl, c.nominalFields(n))
	case *ast.EnumStatement:
		err = group.DefineEnum(r.decl, c.nominalVariants(n))
	}
	if err != nil {
		c.errorAt(stmt.Span(), "%s", err)
	}
}
