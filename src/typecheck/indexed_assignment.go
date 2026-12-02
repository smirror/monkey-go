package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) indexedAssignment(node *ast.InfixExpression, path ast.AssignmentPath, root *types.Type, ret *returns) *types.Type {
	target := root
	for _, step := range path.Indices {
		index := c.expression(step.Index, nil, ret)
		target = c.updateElementType(target, index, step)
		c.note(step,target)
	}
	if target.Kind() == types.Never {
		c.expression(node.Right,nil,ret)
		return target
	}
	return c.assignValue(node,target,target,ret)
}

// Assignment traverses existing storage, rather than reading an optional
// index result. No implicit unwrapping or widening of containers occurs.
func (c *checker) updateElementType(collection,index *types.Type, step *ast.IndexExpression) *types.Type {
	collection = c.solver.Resolve(collection)
	if collection.Kind() == types.Never || index.Kind() == types.Never {
		return types.NeverType
	}
	if collection == nil || index == nil {
		return nil
	}
	switch collection.Kind() {
	case types.Array:
		c.require(index,types.I64,step.Index.Span())
		return collection.Arguments()[0]
	case types.HashMap:
		args:=collection.Arguments()
		c.require(index,args[0],step.Index.Span())
		return args[1]
	default:
		c.errorAt(step.Span(),"cannot update indexed storage of %s",Display(collection))
		return nil
	}
}
