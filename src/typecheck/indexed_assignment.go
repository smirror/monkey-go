package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) pathAssignment(node *ast.InfixExpression, path ast.AssignmentPath, root *types.Type, ret *returns) *types.Type {
	target := root
	for _, step := range path.Steps {
		switch access := step.(type) {
		case *ast.IndexExpression:
			target = c.updateSubscriptType(target, access, ret)
		case *ast.FieldExpression:
			target = c.updateFieldType(target, access)
		}
		c.note(step, target)
	}
	c.note(node.Left, target)
	if target.Kind() == types.Never {
		c.expression(node.Right, nil, ret)
		return target
	}
	return c.assignValue(node, target, target, ret)
}

func (c *checker) updateSubscriptType(target *types.Type, access *ast.IndexExpression, ret *returns) *types.Type {
	indices := access.Indices()
	for i, step := range indices {
		if target.Kind() == types.Matrix {
			return c.matrixWrite(target, indices[i:], access, ret)
		}
		if target.Kind() == types.Tensor {
			return c.tensorWrite(target, indices[i:], ret)
		}
		index := c.expression(step, c.hashKeyHint(target, step), ret)
		target = c.updateElementType(target, index, step)
	}
	return target
}

func (c *checker) updateFieldType(collection *types.Type, field *ast.FieldExpression) *types.Type {
	collection = c.solver.Resolve(collection)
	if collection == nil || collection.Kind() == types.Never {
		return collection
	}
	if collection.IsModuleNamespace() {
		c.errorAt(field.Span(), "module exports are immutable; copy the exported value into a local binding")
		return nil
	}
	if collection.Kind() != types.Struct {
		c.errorAt(field.Name.Span, "cannot update field %s on %s", field.Name.Literal, Display(collection))
		return nil
	}
	_, typ, ok := collection.FieldIndex(field.Name.Literal)
	if !ok {
		c.errorAt(field.Name.Span, "unknown field %s on %s", field.Name.Literal, Display(collection))
	}
	return typ
}

// Assignment traverses existing storage, rather than reading an optional
// index result. No implicit unwrapping or widening of containers occurs.
func (c *checker) updateElementType(collection, index *types.Type, step ast.Expression) *types.Type {
	collection = c.solver.Resolve(collection)
	if collection.Kind() == types.Never || index.Kind() == types.Never {
		return types.NeverType
	}
	if collection == nil || index == nil {
		return nil
	}
	switch collection.Kind() {
	case types.Array:
		c.require(index, types.I64, step.Span())
		return collection.Arguments()[0]
	case types.HashMap:
		args := collection.Arguments()
		c.require(index, args[0], step.Span())
		return args[1]
	default:
		c.errorAt(step.Span(), "cannot update indexed storage of %s", Display(collection))
		return nil
	}
}
