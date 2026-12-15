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
	importedMethods map[string]types.ModuleMethod
	receiver *types.Type
	contract *types.Interface
}

func (c *checker) implDeclaration(node *ast.ImplStatement) *types.Type {
	restore:=c.enterTypeParameterScope();defer restore()
	vars:=c.declareTypeParameters(node.ReceiverParameters)
	if len(vars)!=len(node.ReceiverParameters){return nil}
	layout := c.annotation(node.Receiver)
	if types.IntrinsicReceiver(layout) {
		return c.intrinsicImpl(node, layout)
	}
	if !c.validMethodOwner(layout,node.Receiver.Span(),"impl") {return nil}
	if !c.validateGenericReceiver(layout,vars,node.Receiver.Span()){return nil}
	contract:=c.interfaceNamed(node.Contract)
	if contract==nil {return nil}
	if c.implConflict(layout,contract) {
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
	return c.registerNominalImpl(node, layout, contract)
}

func (c *checker) registerNominalImpl(node *ast.ImplStatement, layout *types.Type, contract *types.Interface) *types.Type {
	// Allow reuse of a previously declared method if it has the exact
	// signature. Explicit registration is still required per contract.
	witness := make(map[string]semantic.BindingID)
	foreign:=make(map[string]types.ModuleMethod)
	for _, requirement := range contract.Methods() {
		id,method:=c.lookupMethod(layout,requirement.Name)
		var bound *types.Type
		if id!=0 {
			fn:=c.solver.Resolve(c.bindings[id])
			bound=boundMethodSignature(types.BindReceiverOnly(fn,layout))
			if !c.addReceiverObligations(types.MethodReceiver(fn),layout,node.Span()){return nil}
			witness[requirement.Name]=id
		} else if method.Signature!=nil {
			bound=types.ModuleBoundMethod(method,layout)
			if !c.addReceiverObligations(method.Receiver,layout,node.Span()){return nil}
			foreign[requirement.Name]=method
		}
		if bound==nil {
			c.errorAt(node.Span(),"%s does not satisfy interface %s: missing method %s",Display(layout),contract.Name(),requirement.Name)
			return nil
		}
		if !types.Equal(bound,requirement.Signature) {
			c.errorAt(node.Span(),"%s does not satisfy interface %s: method %s has %s, expected %s",Display(layout),contract.Name(),requirement.Name,Display(bound),Display(requirement.Signature))
			return nil
		}
	}
	return c.registerImpl(node, implementation{methods:witness, importedMethods:foreign, receiver:layout, contract:contract})
}

func (c *checker) registerImpl(node *ast.ImplStatement, impl implementation) *types.Type {
	key := implKey{types.MethodReceiverKey(impl.receiver), impl.contract.ID()}
	c.bind(node.Binding, types.UnitType)
	impl.marker = c.binding(node.Binding)
	c.impls = maps.Clone(c.impls)
	c.impls[key] = impl
	return types.UnitType
}

func (c *checker) intrinsicImpl(node *ast.ImplStatement, receiver *types.Type) *types.Type {
	contract := c.interfaceNamed(node.Contract)
	if contract == nil {
		return nil
	}
	if node.Contract.Qualifier.Literal != "" {
		c.errorAt(node.Contract.Span(), "only the module declaring %s can register a builtin impl", contract.Name())
		return nil
	}
	if len(node.Methods) != 0 || len(node.ReceiverParameters) != 0 {
		c.errorAt(node.Span(), "builtin impl requires a concrete receiver and an empty body")
		return nil
	}
	if !types.ValidIntrinsicImpl(receiver, contract) {
		c.errorAt(node.Span(), "%s has no matching intrinsic methods for %s", Display(receiver), contract.Name())
		return nil
	}
	if _, exists := c.impls[implKey{receiver.ID(), contract.ID()}]; exists {
		c.errorAt(node.Span(), "duplicate impl of %s for %s", contract.Name(), Display(receiver))
		return nil
	}
	return c.registerImpl(node, implementation{receiver:receiver, contract:contract})
}

func(c *checker) implConflict(receiver *types.Type,contract *types.Interface)bool{
	for _,impl:=range c.impls{
		if impl.contract.ID()==contract.ID()&&types.ReceiverTemplatesOverlap(receiver,impl.receiver){return true}
	}
	for _,ns:=range c.moduleImports{
		for _,impl:=range ns.PublicModuleMembers().Impls{
			if impl.Contract.ID()==contract.ID()&&types.ReceiverTemplatesOverlap(receiver,impl.Receiver){return true}
		}
	}
	return false
}
