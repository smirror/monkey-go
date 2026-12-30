package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type dynamicCoercion struct {
	source, target *types.Type
}

// Only an explicitly dynamic expected type requests existential packing.
// Existing containers and unrelated contracts are not converted implicitly.
func (c *checker) coerceDynamic(node ast.Expression, actual, expected *types.Type) *types.Type {
	if expected.Kind() != types.Dynamic || actual == nil {
		return actual
	}
	actual = c.solver.Resolve(actual)
	if !dynamicSource(actual) {
		return actual
	}
	c.obligations = append(c.obligations, constraintObligation{
		argument: actual, contract: expected.DynamicContract(), span: node.Span(),
		impls: c.impls, moduleImports: c.moduleImports,
	})
	c.result.dynamicCoercions[node] = dynamicCoercion{actual, expected}
	return expected
}

func dynamicSource(source *types.Type) bool {
	switch source.Kind() {
	case types.Struct, types.Enum, types.Defined, types.Variable:
		return true
	}
	return types.IntrinsicReceiver(source)
}

// DynamicCoercion exposes checked existential packing, excluding sequence
// widenings recorded in the same lowering table.
func (r *Result) DynamicCoercion(expr ast.Expression) (source, target *types.Type) {
	if !canLower(r) {
		return nil, nil
	}
	packed := r.dynamicCoercions[expr]
	if packed.target.Kind() != types.Dynamic {
		return nil, nil
	}
	return packed.source, packed.target
}
