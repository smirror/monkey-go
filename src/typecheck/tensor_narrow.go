package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (c *checker) tensorNarrowMember(field *ast.FieldExpression) bool {
	name, ok := field.Left.(*ast.Identifier)
	return ok && name.Value == "Tensor" && field.Name.Literal == "narrow" && c.result.Analysis.TypeMembers[field]
}

func (c *checker) tensorNarrowCall(node *ast.CallExpression, index *ast.IndexExpression, ret *returns) *types.Type {
	if len(index.TypeArguments) != 1 {
		c.errorAt(index.Span(), "Tensor.narrow requires one fixed-rank Tensor type argument")
		return nil
	}
	target := c.annotation(index.TypeArguments[0])
	if _, known := target.SequenceRank(); !known {
		c.errorAt(index.Span(), "Tensor.narrow requires a fixed-rank Tensor type")
		return nil
	}
	if !c.arity(node, 1, 1) {
		return nil
	}
	source := construct(types.Tensor, target.Arguments()[0])
	actual := c.expression(node.Arguments[0], source, ret)
	result := construct(types.Option, target)
	signature := functionType([]types.Parameter{{Type: source}}, result)
	c.note(index, signature)
	c.note(index.Left, signature)
	c.result.CallModes[node] = make([]semantic.ArgumentMode, 1)
	c.result.tensorNarrowTargets[node] = target
	if actual.Kind() == types.Never {
		return actual
	}
	return result
}

func (l interpreterLowering) lowerTensorNarrow(n *ast.CallExpression, target *types.Type) *ast.CallExpression {
	out := *n
	out.TensorNarrowTarget = target
	out.Arguments = make([]ast.Expression, len(n.Arguments))
	for i, arg := range n.Arguments {
		out.Arguments[i] = ast.Rewrite(arg, l.node).(ast.Expression)
	}
	return &out
}

func (l interpreterLowering) lowerTensorMember(n *ast.CallExpression) *ast.CallExpression {
	if target := l.result.tensorZerosTargets[n]; target != nil {
		return l.lowerTensorZeros(n, target)
	}
	if target := l.result.tensorNarrowTargets[n]; target != nil {
		return l.lowerTensorNarrow(n, target)
	}
	return nil
}
