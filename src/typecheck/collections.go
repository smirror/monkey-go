package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *checker) array(node *ast.ArrayLiteral, expected *types.Type, ret *returns) *types.Type {
	if expected.Kind() == types.Matrix {
		matrix, ok := ast.RectangularArrayLiteral(node)
		if !ok {
			c.errorAt(node.Span(), "Matrix literal requires nonempty rectangular literal rows")
			return nil
		}
		c.result.contextualMatrices[node] = matrix
		return c.matrix(matrix, expected, ret)
	}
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
	for _, pair := range node.Pairs {
		typ := c.expression(pair.Key, keyType, ret)
		if invalidHashLiteralKey(typ) {
			c.errorAt(pair.Key.Span(), "HashMap key type must be hashable, got %s", Display(typ))
		}
		keys = append(keys, typ)
		values = append(values, c.expression(pair.Value, valueType, ret))
	}
	if keyType == nil {
		keyType = c.collectionElement(keys)
	}
	if valueType == nil {
		valueType = c.collectionElement(values)
	}
	return construct(types.HashMap, keyType, valueType)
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

func invalidHashLiteralKey(t *types.Type)bool{
	return t.Kind()!=types.Invalid && t.Kind()!=types.Never && !hashable(t)
}
