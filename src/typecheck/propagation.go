package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) propagation(node *ast.PropagateExpression, ret *returns) *types.Type {
	value := c.expression(node.Operand, nil, ret)
	if value == nil || value.Kind() == types.Never {
		return value
	}
	if ret == nil || !taggedReturn(ret.expected) {
		c.errorAt(node.Span(), "failure propagation requires a known Option or Result function result")
		return nil
	}
	switch value.Kind() {
	case types.None, types.Option:
		return c.propagateOption(node, value, ret)
	case types.Result:
		return c.propagateResult(node, value, ret)
	default:
		c.errorAt(node.Span(), "failure propagation requires Option or Result, got %s", Display(value))
		return nil
	}
}

func taggedReturn(typ *types.Type) bool {
	return typ.Kind() == types.Option || typ.Kind() == types.Result
}

func (c *checker) propagateOption(node *ast.PropagateExpression, value *types.Type, ret *returns) *types.Type {
	if ret.expected.Kind() != types.Option {
		c.errorAt(node.Span(), "cannot propagate Option from a Result function")
		return nil
	}
	ret.values = append(ret.values, types.NoneType)
	if value.Kind() == types.None {
		return types.NeverType
	}
	return value.Arguments()[0]
}

func (c *checker) propagateResult(node *ast.PropagateExpression, value *types.Type, ret *returns) *types.Type {
	if ret.expected.Kind() != types.Result {
		c.errorAt(node.Span(), "cannot propagate Result from an Option function")
		return nil
	}
	args := value.Arguments()
	errorType := args[1]
	c.require(errorType, ret.expected.Arguments()[1], node.Span())
	if errorType.Kind() != types.Never {
		ret.values = append(ret.values, construct(types.Result, types.NeverType, errorType))
	}
	return args[0]
}
