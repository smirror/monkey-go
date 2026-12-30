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
	marker          semantic.BindingID
	methods         map[string]semantic.BindingID
	importedMethods map[string]types.ModuleMethod
	receiver        *types.Type
	contract        *types.Interface
}

func (c *checker) implDeclaration(node *ast.ImplStatement) *types.Type {
	restore := c.enterTypeParameterScope()
	defer restore()
	vars := c.declareTypeParameters(node.ReceiverParameters)
	if len(vars) != len(node.ReceiverParameters) {
		return nil
	}
	layout := c.annotation(node.Receiver)
	if types.IntrinsicReceiver(layout) {
		return c.intrinsicImpl(node, layout)
	}
	if !c.validMethodOwner(layout, node.Receiver.Span(), "impl") {
		return nil
	}
	if !c.validateGenericReceiver(layout, vars, node.Receiver.Span()) {
		return nil
	}
	contract := c.interfaceNamed(node.Contract)
	if contract == nil {
		return nil
	}
	parts := contract.Components()
	for _, part := range parts {
		if c.implConflict(layout, part) {
			c.errorAt(node.Span(), "duplicate impl of %s for %s", part.Name(), Display(layout))
			return nil
		}
	}
	if !c.checkImplMethods(node, contract) {
		return nil
	}
	return c.registerImpl(node, layout, parts)
}

func (c *checker) checkImplMethods(node *ast.ImplStatement, contract *types.Interface) bool {
	for _, method := range node.Methods {
		required, ok := contract.Method(method.Name.Literal)
		if !ok {
			c.errorAt(method.Name.Span, "interface %s has no method %s", contract.Name(), method.Name.Literal)
			return false
		}
		if c.methodWithContract(method, required) == nil {
			return false
		}
	}
	return true
}

func (c *checker) bindWitnesses(node *ast.ImplStatement, impl *implementation) bool {
	impl.methods = make(map[string]semantic.BindingID)
	impl.importedMethods = make(map[string]types.ModuleMethod)
	for _, requirement := range impl.contract.Methods() {
		if !c.bindWitness(node, *impl, requirement) {
			return false
		}
	}
	return true
}

func (c *checker) bindWitness(node *ast.ImplStatement, impl implementation, req types.Requirement) bool {
	id, method := c.lookupMethod(impl.receiver, req.Name)
	var bound, template *types.Type
	switch {
	case id != 0:
		fn := c.solver.Resolve(c.bindings[id])
		bound = boundMethodSignature(types.BindReceiverOnly(fn, impl.receiver))
		template = types.MethodReceiver(fn)
		impl.methods[req.Name] = id
	case method.Signature != nil:
		bound = types.ModuleBoundMethod(method, impl.receiver)
		template = method.Receiver
		impl.importedMethods[req.Name] = method
	}
	if template != nil && !c.addReceiverObligations(template, impl.receiver, node.Span()) {
		return false
	}
	if bound == nil {
		c.errorAt(node.Span(), "%s does not satisfy interface %s: missing method %s", Display(impl.receiver), impl.contract.Name(), req.Name)
		return false
	}
	if !types.Equal(bound, req.Signature) {
		c.errorAt(node.Span(), "%s does not satisfy interface %s: method %s has %s, expected %s", Display(impl.receiver), impl.contract.Name(), req.Name, Display(bound), Display(req.Signature))
		return false
	}
	return true
}

// A grouped impl publishes one ordinary witness per nominal component. The
// whole block has one execution marker and becomes visible in one snapshot.
func (c *checker) registerImpl(node *ast.ImplStatement, receiver *types.Type, parts []*types.Interface) *types.Type {
	key := types.MethodReceiverKey(receiver)
	next := maps.Clone(c.impls)
	for _, part := range parts {
		impl := implementation{receiver: receiver, contract: part, marker: c.binding(node.Binding)}
		if !types.IntrinsicReceiver(receiver) && !c.bindWitnesses(node, &impl) {
			return nil
		}
		next[implKey{key, part.ID()}] = impl
	}
	c.bind(node.Binding, types.UnitType)
	c.impls = next
	return types.UnitType
}

func (c *checker) intrinsicImpl(node *ast.ImplStatement, receiver *types.Type) *types.Type {
	contract := c.interfaceNamed(node.Contract)
	if contract == nil {
		return nil
	}
	parts := contract.Components()
	for _, part := range parts {
		// A local composition must not confer ownership of an imported bound.
		if node.Contract.Qualifier.Literal != "" || c.interfaces[part.Name()] != part {
			c.errorAt(node.Contract.Span(), "only the module declaring %s can register a builtin impl", part.Name())
			return nil
		}
		if _, exists := c.impls[implKey{receiver.ID(), part.ID()}]; exists {
			c.errorAt(node.Span(), "duplicate impl of %s for %s", part.Name(), Display(receiver))
			return nil
		}
	}
	if len(node.Methods) != 0 || len(node.ReceiverParameters) != 0 {
		c.errorAt(node.Span(), "builtin impl requires a concrete receiver and an empty body")
		return nil
	}
	if !types.ValidIntrinsicImpl(receiver, contract) {
		c.errorAt(node.Span(), "%s has no matching intrinsic methods for %s", Display(receiver), contract.Name())
		return nil
	}
	return c.registerImpl(node, receiver, parts)
}

func (c *checker) implConflict(receiver *types.Type, contract *types.Interface) bool {
	for _, impl := range c.impls {
		if impl.contract.ID() == contract.ID() && types.ReceiverTemplatesOverlap(receiver, impl.receiver) {
			return true
		}
	}
	for _, ns := range c.moduleImports {
		for _, impl := range ns.PublicModuleMembers().Impls {
			if impl.Contract.ID() == contract.ID() && types.ReceiverTemplatesOverlap(receiver, impl.Receiver) {
				return true
			}
		}
	}
	return false
}
