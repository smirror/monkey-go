package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Generic nominal declarations use the same rigid parameter scope as
// generic functions. They do not introduce implicit type constraints.
func (c *checker) nominalParameters(params []*ast.TypeExpression) []*types.Type {
	for _, param := range params {
		if param.Constraint != nil {
			c.errorAt(param.Span(), "generic nominal type parameters cannot have interface bounds yet")
			return nil
		}
	}
	return c.declareTypeParameters(params)
}

func (c *checker) genericStructDeclaration(node *ast.StructStatement) *types.Type {
	previous:=c.definingGeneric
	c.definingGeneric=node.Name.Literal
	defer func(){c.definingGeneric=previous}()
	restore := c.enterTypeParameterScope()
	defer restore()
	params := c.nominalParameters(node.TypeParameters)
	if len(params) != len(node.TypeParameters) { return nil }
	fields := make([]types.Field, len(node.Fields))
	for i, field := range node.Fields {
		fields[i] = types.Field{Name: field.Name.Literal, Type: c.annotation(field.Type)}
	}
	decl, err := types.NewGenericStruct(node.Name.Literal, params, fields)
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
		return nil
	}
	c.genericTypes[node.Name.Literal] = decl
	c.ownedNominals[decl.ID()]=true
	return types.UnitType
}

func (c *checker) genericEnumDeclaration(node *ast.EnumStatement) *types.Type {
	previous:=c.definingGeneric
	c.definingGeneric=node.Name.Literal
	defer func(){c.definingGeneric=previous}()
	restore := c.enterTypeParameterScope()
	defer restore()
	params := c.nominalParameters(node.TypeParameters)
	if len(params) != len(node.TypeParameters) { return nil }
	variants := make([]types.Variant, len(node.Variants))
	for i, variant := range node.Variants {
		variants[i] = types.Variant{Name: variant.Name.Literal, Payload: c.annotationArguments(variant.Payload)}
	}
	decl, err := types.NewGenericEnum(node.Name.Literal, params, variants)
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
		return nil
	}
	c.genericTypes[node.Name.Literal] = decl
	c.ownedNominals[decl.ID()]=true
	return types.UnitType
}

func (c *checker) applyNominal(node *ast.TypeExpression, decl *types.Nominal, args []*types.Type) *types.Type {
	typ, err := decl.Apply(args...)
	if err != nil { c.errorAt(node.Span(), "%s", err.Error()) }
	return typ
}

// Construction can use explicit type arguments, an expected application
// of the same declaration, or fresh variables constrained by the payloads.
// Ordinary type annotations always require the full argument list.
func (c *checker) constructionLayout(node *ast.TypeExpression, expected *types.Type) *types.Type {
	if len(node.Arguments)!=0 {return c.annotation(node)}
	decl := c.genericTypes[node.Token.Literal]
	if node.Qualifier.Literal!="" {
		entry,ok:=c.moduleType(node)
		if !ok {return nil}
		if entry.Contract!=nil {
			c.errorAt(node.Span(),"interface %s is only a generic constraint",node.String())
			return nil
		}
		decl=entry.Generic
		if decl==nil {return c.note(node,entry.Closed)}
	}
	if decl == nil {return c.annotation(node)}
	if decl.Matches(expected) {
		return c.note(node, expected)
	}
	args := make([]*types.Type, decl.Arity())
	for i := range args { args[i] = types.FreshVariable() }
	return c.note(node, c.applyNominal(node, decl, args))
}

// Erased generic functions may read already-constructed generic records,
// but a runtime allocation or exact enum pattern must carry its concrete
// nominal identity. Reject open layouts after inference, never emit a
// layout containing a rigid or generalized variable into executable syntax.
type runtimeLayout struct {
	node ast.Node
	typ *types.Type
}

func (c *checker) requireRuntimeLayout(node ast.Node, typ *types.Type) {
	if len(typ.Arguments()) != 0 {
		c.runtimeLayouts = append(c.runtimeLayouts, runtimeLayout{node, typ})
	}
}

func (c *checker) checkRuntimeLayouts() bool {
	for _, layout := range c.runtimeLayouts {
		if !types.Concrete(c.solver.Resolve(layout.typ)) {
			c.errorAt(layout.node.Span(), "generic nominal construction or pattern requires a concrete runtime type; provide type arguments or a concrete context")
			return false
		}
	}
	return true
}
