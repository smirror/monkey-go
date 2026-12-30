package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Intermediate lookups unwrap only the lookup's outer Option, not any
// stored Option value. Absence at any coordinate yields None.
func (c *checker) subscript(node *ast.IndexExpression, ret *returns) *types.Type {
	collection := c.expression(node.Left, nil, ret)
	c.needShape(collection)
	if collection == nil {
		return nil
	}
	return c.subscriptCollection(node, collection, ret)
}

func (c *checker) subscriptCollection(node *ast.IndexExpression, collection *types.Type, ret *returns) *types.Type {
	if collection.Kind() == types.Matrix {
		return c.matrixRead(collection, node.Indices(), false, node, ret)
	}
	if collection.Kind() == types.Tensor {
		return c.tensorRead(collection, node.Indices(), ret)
	}
	if collection.Kind() == types.Never {
		c.checkUnreachable(node.Indices(), nil, ret)
		return collection
	}
	if len(node.AdditionalIndices) == 0 {
		index := c.expression(node.Index, c.hashKeyHint(collection, node.Index), ret)
		return c.positionalIndexType(collection, index, indexSite{syntax: node.Index, span: node.Span()})
	}
	indices := node.Indices()
	for i, coordinate := range indices {
		if collection.Kind() == types.Matrix {
			return c.matrixRead(collection, indices[i:], i != 0, node, ret)
		}
		if collection.Kind() == types.Tensor {
			return c.tensorRead(collection, indices[i:], ret)
		}
		index := c.subscriptCoordinateExpected(coordinate, i != 0, c.hashKeyHint(collection, coordinate), ret)
		if index.Kind() == types.Never {
			c.checkUnreachable(indices[i+1:], nil, ret)
			if i == 0 {
				return index
			}
			return types.NoneType
		}
		last := i == len(node.AdditionalIndices)
		value := c.positionalIndexType(collection, index, indexSite{syntax: coordinate, span: coordinate.Span(), optional: !last})
		if last {
			return c.join(value, types.NoneType)
		}
		if value.Kind() != types.Option {
			return value
		}
		collection = value.Arguments()[0]
		if collection.Kind() == types.Never {
			// For example, a statically out-of-range tuple position has
			// Option<Never> lookup type, and the read returns None.
			return types.NoneType
		}
	}
	return nil
}

// Later coordinates may not run if an earlier lookup is absent. Merge
// normal flows so facts established only on the evaluated path do not leak.
func (c *checker) subscriptCoordinate(node ast.Expression, optional bool, ret *returns) *types.Type {
	return c.subscriptCoordinateExpected(node, optional, nil, ret)
}

func (c *checker) subscriptCoordinateExpected(node ast.Expression, optional bool, expected *types.Type, ret *returns) *types.Type {
	if !optional {
		return c.expression(node, expected, ret)
	}
	before := c.flow
	value, after := c.inFlow(before, func() *types.Type {
		return c.expression(node, expected, ret)
	})
	c.flow = mergeNormalFlow(flowBranch{value, after}, flowBranch{types.NoneType, before})
	return value
}

func (c *checker) hashKeyHint(collection *types.Type, expr ast.Expression) *types.Type {
	key := typeArgument(c.solver.Resolve(collection), types.HashMap, 0)
	return numericOperandHint(expr, key)
}
