package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type dynamicCoercion struct {
	source,target *types.Type
}

// Only an explicitly dynamic expected type requests existential packing.
// No implicit conversion of already-built Array/Ref or unrelated contracts.
func (c *checker) coerceDynamic(node ast.Expression, actual, expected *types.Type) *types.Type {
	if expected.Kind()!=types.Dynamic || actual==nil { return actual }
	actual=c.solver.Resolve(actual)
	switch actual.Kind() {
	case types.Struct,types.Enum,types.Defined,types.Variable:
		c.obligations=append(c.obligations,constraintObligation{argument:actual,contract:expected.DynamicContract(),span:node.Span(),impls:c.impls,moduleImports:c.moduleImports})
		c.result.dynamicCoercions[node]=dynamicCoercion{actual,expected}
		return expected
	default:
		return actual
	}
}
