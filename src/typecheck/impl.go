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
	if !c.validMethodOwner(layout,node.Receiver.Span(),"impl") {return nil}
	if !c.validateGenericReceiver(layout,vars,node.Receiver.Span()){return nil}
	contract:=c.interfaceNamed(node.Contract)
	if contract==nil {return nil}
	key := implKey{types.MethodReceiverKey(layout), contract.ID()}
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
	c.bind(node.Binding, types.UnitType)
	c.impls = maps.Clone(c.impls)
	c.impls[key] = implementation{marker:c.binding(node.Binding),methods:witness,importedMethods:foreign,receiver:layout,contract:contract}
	return types.UnitType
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
