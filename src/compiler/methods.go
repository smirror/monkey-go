package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func(c *compiler) methodDeclaration(node *ast.MethodStatement){
	slot,ok:=c.allocateSlot(node.Binding)
	if !ok{return}
	id:=c.checked.Analysis.Declarations[node.Binding]
	if c.methodSlots==nil{c.methodSlots=make(map[semantic.BindingID]uint32)}
	c.methodSlots[id]=slot
	c.emit(bytecode.Reserve,slot,node.Span())
	fn:=node.Function
	typ:=c.nodeType(fn)
	if typ.Kind()==types.Quantified{
		c.declareGenericTemplate(node,fn,id)
	}else{
		c.functionValue(fn)
	}
	c.emit(bytecode.Store,slot,node.Span())
	c.emit(bytecode.Pop,0,node.Span())
	c.constant(bytecode.Literal{Kind:types.Unit},node.Span())
}

func(c *compiler) implDeclaration(node *ast.ImplStatement){
	for _,method:=range node.Methods{
		c.methodDeclaration(method)
		c.emit(bytecode.Pop,0,method.Span())
	}
	slot,ok:=c.allocateSlot(node.Binding)
	if !ok{return}
	c.constant(bytecode.Literal{Kind:types.Unit},node.Span())
	c.emit(bytecode.Bind,slot,node.Span())
}

type checkedMethodSite struct {
	node *ast.CallExpression
	field *ast.FieldExpression
	id semantic.BindingID
	contract *types.Interface
	imported types.ModuleMethod
	signature *types.Type
}

func (s checkedMethodSite) resolved() bool {
	if s.contract != nil {
		return true
	}
	return s.id != 0 || s.imported.Signature != nil
}

func(c *compiler) methodCall(node *ast.CallExpression)bool{
	analysis:=c.checked.Analysis
	site:=checkedMethodSite{node:node,id:analysis.MethodCalls[node],contract:analysis.ConstraintCalls[node],imported:analysis.ImportedMethodCalls[node]}
	if !site.resolved(){return false}
	if !c.prepareMethodSite(&site){return true}
	if c.dynamicMethod(site){return true}
	if site.contract != nil && types.IntrinsicReceiver(c.nodeType(site.field.Left)) {
		return c.emitCollectionCall(node, site.field.Name.Literal, site.field.Left)
	}
	if !c.loadMethod(site){return true}
	c.emitMethodCall(site)
	return true
}

func(c *compiler) prepareMethodSite(site *checkedMethodSite)bool{
	site.field=methodField(site.node)
	if site.field==nil{c.fail(site.node,"invalid checked method call");return false}
	site.signature=types.Substitute(c.checked.CallSignature(site.node),c.substitution)
	if site.signature.Kind()!=types.Function{
		c.fail(site.node,"compiled method requires a concrete checked signature")
		return false
	}
	if !types.Concrete(site.signature){
		c.fail(site.node,"compiled method requires a concrete checked signature")
		return false
	}
	return true
}

func(c *compiler) emitMethodCall(site checkedMethodSite){
	c.expression(site.field.Left)
	for _,arg:=range site.node.Arguments{c.expression(arg)}
	pc:=c.emit(bytecode.CallValue,uint32(len(site.node.Arguments)+1),site.node.Span())
	if c.program.CallNames==nil{c.program.CallNames=make(map[int]string)}
	c.program.CallNames[pc]=site.field.Name.Literal
}

func methodField(node *ast.CallExpression)*ast.FieldExpression{
	target:=node.Function
	if index,ok:=target.(*ast.IndexExpression);ok{target=index.Left}
	field,_:=target.(*ast.FieldExpression)
	return field
}

func(c *compiler) loadMethod(site checkedMethodSite)bool{
	target,ok:=c.methodTarget(site)
	if !ok{c.fail(site.node,"checked method binding is not available");return false}
	return c.emitCallableTarget(target,site.signature,site.node)
}

func(c *compiler) methodTarget(site checkedMethodSite)(callableTarget,bool){
	if site.contract!=nil{
		return c.witnessTarget(c.nodeType(site.field.Left),site.contract,site.field.Name.Literal)
	}
	if site.imported.Signature!=nil{return c.importedMethodTarget(site.imported)}
	slot,ok:=c.slots[site.id]
	template:=c.genericTemplates[site.id]
	return callableTarget{slot:slot,op:bytecode.Load,template:template},ok
}

type callableTarget struct{
	slot uint32
	op bytecode.Opcode
	template genericTemplate
}

func(c *compiler) emitCallableTarget(target callableTarget,sig *types.Type,site ast.Node)bool{
	c.emit(target.op,target.slot,site.Span())
	return c.emitTemplateSpecialization(target.template,sig,site)
}

func(c *compiler) emitTemplateSpecialization(template genericTemplate,sig *types.Type,site ast.Node)bool{
	if template.fn==nil{return true}
	if sig.Kind()==types.Quantified{return c.exposeMember(template,sig,site)}
	index,ok:=c.specialization(template,sig,site)
	if !ok{return false}
	c.emit(bytecode.Specialize,index,site.Span())
	return true
}

func(c *compiler) witnessTarget(receiver *types.Type,contract *types.Interface,name string)(callableTarget,bool){
	for _,w:=range c.witnesses{
		if !matchesWitness(w,receiver,contract){continue}
		if target,ok:=c.witnessBinding(w,name,"");ok{return target,true}
	}
	for _,w:=range c.moduleWitnesses{
		if !matchesWitness(w.witness,receiver,contract){continue}
		if target,ok:=c.witnessBinding(w.witness,name,w.unit);ok{return target,true}
	}
	return callableTarget{},false
}

func matchesWitness(w semantic.ConstraintWitness,receiver *types.Type,contract *types.Interface)bool{
	return types.Equal(w.Argument,receiver) && contract.Includes(w.Contract)
}

func(c *compiler) witnessBinding(w semantic.ConstraintWitness,name string,unit types.ID)(callableTarget,bool){
	if id:=w.Methods[name];id!=0{
		return c.rootMethodTarget(unit,id)
	}
	if method:=w.ImportedMethods[name];method.Signature!=nil{return c.importedMethodTarget(method)}
	return callableTarget{},false
}

func(c *compiler) rootMethodTarget(unit types.ID,id semantic.BindingID)(callableTarget,bool){
	methods,templates:=c.methodSlots,c.genericTemplates
	if module:=c.modules[unit];module!=nil{
		methods,templates=module.methods,module.templates
	}else if c.moduleID!=""{
		methods,templates=c.entryMethods,c.entryTemplates
	}
	slot,ok:=methods[id]
	return callableTarget{slot:slot,op:bytecode.LoadRootMethod,template:templates[id]},ok
}
