package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"slices"
	"strconv"
)

func hasNaturalParameter(params []*ast.TypeExpression) bool {
	return slices.ContainsFunc(params, func(p *ast.TypeExpression) bool { return p.Form == ast.NaturalParameter })
}

// Resolve natural arguments only in a slot declared with const. In
// particular, neither a value binding nor a type parameter can supply one.
func (c *checker) genericArgument(node *ast.TypeExpression, natural bool) *types.Type {
	if !natural {
		return c.annotation(node)
	}
	arg := c.naturalArgument(node)
	if !arg.IsNatural() {
		c.errorAt(node.Span(), "expected a nonnegative i64 literal or natural parameter, got %s", node.String())
		return nil
	}
	return c.note(node, arg)
}

func (c *checker) naturalArgument(node *ast.TypeExpression) *types.Type {
	switch node.Form {
	case ast.NaturalLiteral:
		n, err := strconv.ParseInt(node.Token.Literal, 0, 64)
		if err == nil {
			return types.NaturalLiteral(n)
		}
	case ast.NamedType:
		if node.Qualifier.Literal == "" && len(node.Arguments) == 0 {
			return c.typeNames[node.Token.Literal]
		}
	}
	return nil
}

func (c *checker) nominalAnnotation(node *ast.TypeExpression, decl *types.Nominal) *types.Type {
	params := decl.Parameters()
	if len(params) != len(node.Arguments) {
		c.errorAt(node.Span(), "invalid type arguments for %s: expected %d", node.Token.Literal, len(params))
		return nil
	}
	for i, arg := range node.Arguments {
		params[i] = c.genericArgument(arg, params[i].IsNatural())
		if params[i] == nil {
			return nil
		}
	}
	return c.applyNominal(node, decl, params)
}

func (c *checker) defineGenericStruct(group *types.GenericNominalGroup, decl *types.Nominal, node *ast.StructStatement) error {
	fields := c.nominalFields(node)
	if !hasNaturalParameter(node.TypeParameters) {
		return group.DefineStruct(decl, fields)
	}
	shapes := make(map[int][]*types.Type)
	for i, field := range node.Fields {
		if field.Shape != nil {
			axes := make([]*types.Type, len(field.Shape))
			for j, axis := range field.Shape {
				axes[j] = c.genericArgument(axis, true)
			}
			shapes[i] = axes
		}
	}
	return group.DefineShapedStruct(decl, fields, shapes)
}
