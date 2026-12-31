package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) destructure(node *ast.DestructureStatement, ret *returns) *types.Type {
	expected := c.annotation(node.Annotation)
	actual := c.expression(node.Value, expected, ret)
	if actual == nil {
		return nil
	}
	if expected != nil && actual.Kind() != types.Never {
		actual = expected
	}
	c.bindDestructure(node.Pattern, actual, node.Mutable && expected == nil)
	return actual
}

func (c *checker) bindDestructure(pattern *ast.Pattern, typ *types.Type, specialize bool) {
	switch pattern.Kind {
	case ast.BindingPattern:
		if specialize && typ.Kind() == types.Quantified {
			typ = c.instantiate(typ, pattern.Span())
		}
		c.bind(pattern.Name, typ)
	case ast.TuplePattern:
		c.bindTupleFields(pattern, typ, specialize)
	case ast.StructPattern:
		c.bindStructFields(pattern, typ, specialize)
	case ast.LiteralPattern:
		c.require(typ, types.UnitType, pattern.Span())
		c.note(pattern.Literal, types.UnitType)
	}
	c.note(pattern, typ)
}

func (c *checker) bindTupleFields(pattern *ast.Pattern, typ *types.Type, specialize bool) {
	fields, ok := destructureFields(c.solver.Resolve(typ), len(pattern.Elements))
	if !ok {
		c.errorAt(pattern.Span(), "tuple destructuring requires %d elements in every possible value, got %s", len(pattern.Elements), Display(typ))
		return
	}
	for i, element := range pattern.Elements {
		c.bindDestructure(element, fields[i], specialize)
	}
}
