package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) genericConstraint(node *ast.TypeExpression) *types.Interface {
	return c.resolveConstraint(node, types.IntersectInterfaces)
}

func (c *checker) resolveConstraint(node *ast.TypeExpression, combine func(...*types.Interface) (*types.Interface, error)) *types.Interface {
	if node.Form != ast.ConstraintIntersection {
		return c.interfaceNamed(node)
	}
	contracts := c.interfaceNames(node.Arguments)
	if contracts == nil {
		return nil
	}
	bound, err := combine(contracts...)
	if err != nil {
		c.errorAt(node.Span(), "%s", err)
		return nil
	}
	return bound
}

func (c *checker) interfaceNames(parts []*ast.TypeExpression) []*types.Interface {
	contracts := make([]*types.Interface, 0, len(parts))
	for _, part := range parts {
		contract := c.interfaceNamed(part)
		if contract == nil {
			return nil
		}
		contracts = append(contracts, contract)
	}
	return contracts
}
