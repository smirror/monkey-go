package typecheck

import (
	"cmp"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

func (c *checker) array(node *ast.ArrayLiteral, expected *types.Type, ret *returns) *types.Type {
	element := typeArgument(expected, types.Array, 0)
	values := make([]*types.Type, len(node.Elements))
	for i, expr := range node.Elements {
		values[i] = c.expression(expr, element, ret)
	}
	if element == nil {
		element = c.collectionElement(values)
	}
	return construct(types.Array, element)
}

func (c *checker) collectionElement(values []*types.Type) *types.Type {
	if len(values) == 0 {
		return types.FreshVariable()
	}
	return c.join(values...)
}

func (c *checker) hashMap(node *ast.HashMapLiteral, expected *types.Type, ret *returns) *types.Type {
	keyType := typeArgument(expected, types.HashMap, 0)
	valueType := typeArgument(expected, types.HashMap, 1)
	var keys, values []*types.Type
	c.flow = c.withoutMutableFacts(c.flow)
	for _, key := range orderedKeys(node) {
		// Hash literal pair order is unspecified. Facts established by one
		// pair must not justify operations in another pair.
		_, _ = c.inFlow(c.flow, func() *types.Type {
			typ := c.expression(key, keyType, ret)
			if typ != nil && !hashable(typ) {
				c.errorAt(key.Span(), "HashMap key type must be hashable, got %s", Display(typ))
			}
			keys = append(keys, typ)
			value := c.expression(node.Pairs[key], valueType, ret)
			values = append(values, value)
			return value
		})
	}
	if keyType == nil {
		keyType = c.collectionElement(keys)
	}
	if valueType == nil {
		valueType = c.collectionElement(values)
	}
	return construct(types.HashMap, keyType, valueType)
}

func orderedKeys(node *ast.HashMapLiteral) []ast.Expression {
	keys := make([]ast.Expression, 0, len(node.Pairs))
	for key := range node.Pairs {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b ast.Expression) int {
		return cmp.Compare(a.Span().Start.Offset, b.Span().Start.Offset)
	})
	return keys
}

func (c *checker) indexType(collection, index *types.Type, span token.Span, optional bool) *types.Type {
	collection = c.solver.Resolve(collection)
	var value *types.Type
	switch collection.Kind() {
	case types.Array:
		c.require(index, types.I64, span)
		value = collection.Arguments()[0]
	case types.String:
		c.require(index, types.I64, span)
		value = types.Text
	case types.HashMap:
		args := collection.Arguments()
		c.require(index, args[0], span)
		value = args[1]
	case types.Never:
		return collection
	default:
		c.errorAt(span, "cannot index %s", Display(collection))
		return nil
	}
	if optional {
		return construct(types.Option, value)
	}
	return c.join(value, types.NoneType)
}
