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
	return c.nominalGroup([]ast.Statement{node})
}

func (c *checker) genericEnumDeclaration(node *ast.EnumStatement) *types.Type {
	return c.nominalGroup([]ast.Statement{node})
}

func (c *checker) applyNominal(node *ast.TypeExpression, decl *types.Nominal, args []*types.Type) *types.Type {
	typ, err := decl.Apply(args...)
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
	}
	return typ
}

// Construction can use explicit type arguments, an expected application
// of the same declaration, or fresh variables constrained by the payloads.
// Ordinary type annotations always require the full argument list.
func (c *checker) constructionLayout(node *ast.TypeExpression, expected *types.Type) *types.Type {
	if len(node.Arguments) != 0 {
		return c.annotation(node)
	}
	decl := c.genericTypes[node.Token.Literal]
	if node.Qualifier.Literal != "" {
		entry, ok := c.moduleType(node)
		if !ok {
			return nil
		}
		if entry.Contract != nil {
			c.errorAt(node.Span(), "interface %s is only a generic constraint", node.String())
			return nil
		}
		decl = entry.Generic
		if decl == nil {
			return c.note(node, entry.Closed)
		}
	}
	if decl == nil {
		return c.annotation(node)
	}
	if decl.Matches(expected) {
		return c.note(node, expected)
	}
	args := make([]*types.Type, decl.Arity())
	for i := range args {
		args[i] = types.FreshVariable()
	}
	return c.note(node, c.applyNominal(node, decl, args))
}

// Checked generic templates may carry open layouts. Every free variable
// must be owned by the surrounding generic scope; concrete specialization
// substitutes those identities before a value is constructed or matched.
type runtimeLayout struct {
	node ast.Node
	typ  *types.Type
}

func (c *checker) requireRuntimeLayout(node ast.Node, typ *types.Type) {
	if len(typ.Arguments()) != 0 {
		c.runtimeLayouts = append(c.runtimeLayouts, runtimeLayout{node, typ})
	}
}

func (c *checker) checkRuntimeLayouts() bool {
	for _, layout := range c.runtimeLayouts {
		typ := c.solver.Resolve(layout.typ)
		for id := range types.FreeVariables(typ) {
			if !c.generalized[id] {
				c.errorAt(layout.node.Span(), "generic nominal construction or pattern requires a concrete runtime type; provide type arguments or a concrete context")
				return false
			}
		}
	}
	return true
}
