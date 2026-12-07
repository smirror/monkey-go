package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

type implKey struct {
	receiver, contract types.ID
}

type implementation struct {
	marker semantic.BindingID
	methods map[string]semantic.BindingID
}

func (c *checker) implDeclaration(node *ast.ImplStatement) *types.Type {
	layout := c.annotation(node.Receiver)
	if layout.Kind() != types.Struct && layout.Kind() != types.Enum {
		c.errorAt(node.Receiver.Span(), "impl receiver requires a declared struct or enum")
		return nil
	}
	contract := c.interfaces[node.Contract.Literal]
	if contract == nil {
		c.errorAt(node.Contract.Span, "unknown interface constraint %s", node.Contract.Literal)
		return nil
	}
	key := implKey{layout.ID(), contract.ID()}
	if _, exists := c.impls[key]; exists {
		c.errorAt(node.Span(), "duplicate impl of %s for %s", contract.Name(), Display(layout))
		return nil
	}
	for _, method := range node.Methods {
		required, ok := contract.Method(method.Name.Literal)
		if !ok {
			c.errorAt(method.Name.Span, "interface %s has no method %s", contract.Name(), method.Name.Literal)
			return nil
		}
		if c.methodWithContract(method, required) == nil {
			return nil
		}
	}
	// Allow reuse of a previously declared method if it has the exact
	// signature. Explicit registration is still required per contract.
	witness := make(map[string]semantic.BindingID)
	for _, requirement := range contract.Methods() {
		id := c.methods[methodKey{layout.ID(), requirement.Name}]
		fn := c.solver.Resolve(c.bindings[id])
		if fn.Kind() != types.Function || len(fn.Parameters()) == 0 {
			c.errorAt(node.Span(), "%s does not satisfy interface %s: missing method %s", Display(layout), contract.Name(), requirement.Name)
			return nil
		}
		bound := functionType(fn.Parameters()[1:], fn.Arguments()[0])
		if !types.Equal(bound, requirement.Signature) {
			c.errorAt(node.Span(), "%s does not satisfy interface %s: method %s has %s, expected %s", Display(layout), contract.Name(), requirement.Name, Display(bound), Display(requirement.Signature))
			return nil
		}
		witness[requirement.Name] = id
	}
	c.bind(node.Binding, types.UnitType)
	c.impls = maps.Clone(c.impls)
	c.impls[key] = implementation{marker: c.binding(node.Binding), methods: witness}
	return types.UnitType
}
