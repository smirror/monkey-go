package semantic

import (
	"monkey-go/ast"
	"monkey-go/types"
)

func allMembers(typ *types.Type, predicate func(*types.Type) bool) bool {
	if typ.Kind() == types.Union {
		for _, member := range typ.Arguments() {
			if !allMembers(member, predicate) {
				return false
			}
		}
		return true
	}
	return predicate(typ)
}

func hashableType(typ *types.Type) bool {
	return allMembers(typ, func(member *types.Type) bool {
		return types.Equal(member, types.I64) || types.Equal(member, types.Bool) ||
			types.Equal(member, types.Text) || member.Kind() == types.Never
	})
}

func (c *checker) array(node *ast.ArrayLiteral, expected *types.Type, scope *returnTypes) *types.Type {
	var element *types.Type
	if expected.Kind() == types.Array {
		element = expected.Arguments()[0]
	}
	values := make([]*types.Type, len(node.Elements))
	exit := false
	for i, item := range node.Elements {
		values[i] = c.expression(item, element, scope)
		if element != nil {
			c.require(item, values[i], element)
		}
		exit = exit || values[i].Kind() == types.Never
	}
	if exit {
		return types.NeverType
	}
	if element != nil {
		return expected
	}
	if len(values) == 0 {
		return c.error(node, "empty Array requires an expected type")
	}
	return applyType(types.Array, joinTypes(values...))
}

func (c *checker) hashMap(node *ast.HashMapLiteral, expected *types.Type, scope *returnTypes) *types.Type {
	var keyType, valueType *types.Type
	if expected.Kind() == types.HashMap {
		args := expected.Arguments()
		keyType, valueType = args[0], args[1]
	}
	keys := make([]*types.Type, 0, len(node.Pairs))
	values := make([]*types.Type, 0, len(node.Pairs))
	exit := false
	for _, key := range sortedKeys(node) {
		k := c.expression(key, keyType, scope)
		value := node.Pairs[key]
		v := c.expression(value, valueType, scope)
		if k != nil && !hashableType(k) {
			c.error(key, "HashMap key type is not hashable: %s", types.SourceString(k))
		}
		if keyType != nil {
			c.require(key, k, keyType)
			c.require(value, v, valueType)
		}
		keys, values = append(keys, k), append(values, v)
		exit = exit || k.Kind() == types.Never || v.Kind() == types.Never
	}
	if exit {
		return types.NeverType
	}
	if keyType != nil {
		return expected
	}
	if len(keys) == 0 {
		return c.error(node, "empty HashMap requires an expected type")
	}
	return applyType(types.HashMap, joinTypes(keys...), joinTypes(values...))
}

func (c *checker) index(node *ast.IndexExpression, scope *returnTypes) *types.Type {
	collection := c.expression(node.Left, nil, scope)
	payload := c.lookupPayload(collection, node.Index, scope)
	if payload == nil {
		return nil
	}
	if c.result.Types[node.Left].Kind() == types.Never || c.result.Types[node.Index].Kind() == types.Never {
		return types.NeverType
	}
	return joinTypes(payload, types.NoneType)
}

// lookupPayload checks the common get/subscript contract before selecting
// its explicit Option or raw-value-or-None representation.
func (c *checker) lookupPayload(collection *types.Type, index ast.Expression, scope *returnTypes) *types.Type {
	var key, payload *types.Type
	switch collection.Kind() {
	case types.Array:
		key, payload = types.I64, collection.Arguments()[0]
	case types.String:
		key, payload = types.I64, types.Text
	case types.HashMap:
		args := collection.Arguments()
		key, payload = args[0], args[1]
	case types.Invalid:
		c.expression(index, nil, scope)
		return nil
	case types.Never:
		c.expression(index, nil, scope)
		return types.NeverType
	default:
		c.expression(index, nil, scope)
		return c.error(index, "indexing is not supported for %s", types.SourceString(collection))
	}
	actual := c.expression(index, key, scope)
	if !c.require(index, actual, key) {
		return nil
	}
	// An uninhabited element type is distinct from an exiting index.
	// The former still permits a lookup that returns None.
	return payload
}
