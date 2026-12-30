package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (c *checker) tensorZerosMember(field *ast.FieldExpression) bool {
	name, ok := field.Left.(*ast.Identifier)
	return ok && name.Value == "Tensor" && field.Name.Literal == "zeros" && c.result.Analysis.TypeMembers[field]
}
func (c *checker) tensorZerosCall(node *ast.CallExpression, index *ast.IndexExpression, ret *returns) *types.Type {
	if len(index.TypeArguments) != 1 {
		c.errorAt(index.Span(), "Tensor.zeros requires exactly one numeric type argument")
		return nil
	}
	element := c.annotation(index.TypeArguments[0])
	if !types.RuntimeNumeric(element) {
		c.errorAt(index.Span(), "Tensor.zeros requires a concrete primitive numeric type")
		return nil
	}
	if !c.arity(node, 1, 1) {
		return nil
	}
	shape := construct(types.Array, types.I64)
	actual := c.expression(node.Arguments[0], shape, ret)
	result := c.shapeResultType(element, node.Arguments[0])
	if result == nil {
		return nil
	}
	signature := functionType([]types.Parameter{{Type: shape}}, result)
	c.note(index, signature)
	c.note(index.Left, signature)
	c.result.CallModes[node] = make([]semantic.ArgumentMode, 1)
	c.result.tensorZerosTargets[node] = result
	if actual.Kind() == types.Never {
		return actual
	}
	return result
}
func (l interpreterLowering) lowerTensorZeros(n *ast.CallExpression, target *types.Type) *ast.CallExpression {
	out := *n
	out.TensorZerosTarget = target.Arguments()[0]
	out.TensorRankResult = target
	out.Arguments = make([]ast.Expression, len(n.Arguments))
	for i, arg := range n.Arguments {
		out.Arguments[i] = ast.Rewrite(arg, l.node).(ast.Expression)
	}
	return &out
}
func (c *checker) tensorRead(t *types.Type, indices []ast.Expression, ret *returns) *types.Type {
	for i, index := range indices {
		if c.subscriptCoordinateExpected(index, true, types.I64, ret).Kind() == types.Never {
			c.checkUnreachable(indices[i+1:], types.I64, ret)
			return types.NoneType
		}
	}
	return c.join(t.Arguments()[0], types.NoneType)
}
func (c *checker) tensorWrite(t *types.Type, indices []ast.Expression, ret *returns) *types.Type {
	for i, index := range indices {
		if c.expression(index, types.I64, ret).Kind() == types.Never {
			c.checkUnreachable(indices[i+1:], types.I64, ret)
			return types.NeverType
		}
	}
	return t.Arguments()[0]
}

// TensorConstructor looks up a resolved type member, never its spelling.
func (r *Result) TensorConstructor(call *ast.CallExpression) (string, *types.Type) {
	if !canLower(r) {
		return "", nil
	}
	if target := r.tensorZerosTargets[call]; target != nil {
		return "zeros", target
	}
	if target := r.tensorNarrowTargets[call]; target != nil {
		return "narrow", target
	}
	return "", nil
}
