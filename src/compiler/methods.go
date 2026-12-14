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
	signature *types.Type
}

func(c *compiler) methodCall(node *ast.CallExpression)bool{
	analysis:=c.checked.Analysis
	site:=checkedMethodSite{node:node,id:analysis.MethodCalls[node],contract:analysis.ConstraintCalls[node]}
	if site.id==0 && site.contract==nil{return false}
	if !c.prepareMethodSite(&site){return true}
	if c.dynamicMethod(site){return true}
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
	id,slot,op,ok:=c.methodSlot(site)
	if !ok{return false}
	c.emit(op,slot,site.node.Span())
	if template,ok:=c.genericTemplates[id];ok{
		index,ok:=c.specialization(template,site.signature,site.node)
		if !ok{return false}
		c.emit(bytecode.Specialize,index,site.node.Span())
	}
	return true
}

func(c *compiler) methodSlot(site checkedMethodSite)(semantic.BindingID,uint32,bytecode.Opcode,bool){
	id:=site.id
	if site.contract!=nil{
		id=c.constraintMethod(site.field,site.contract)
		if id==0{return 0,0,0,false}
		slot,ok:=c.methodSlots[id]
		if !ok{c.fail(site.node,"checked interface method is not available")}
		return id,slot,bytecode.LoadRootMethod,ok
	}
	slot,ok:=c.slots[id]
	if !ok{c.fail(site.node,"checked method binding is not available")}
	return id,slot,bytecode.Load,ok
}

func(c *compiler) constraintMethod(field *ast.FieldExpression,contract *types.Interface)semantic.BindingID{
	receiver:=c.nodeType(field.Left)
	if id:=c.witnessMethod(receiver,contract,field.Name.Literal);id!=0{return id}
	c.fail(field,"compiled interface dispatch requires a local concrete witness")
	return 0
}

func(c *compiler) witnessMethod(receiver *types.Type,contract *types.Interface,name string)semantic.BindingID{
	for _,w:=range c.witnesses{
		if !types.Equal(w.Argument,receiver){continue}
		if !contract.Includes(w.Contract){continue}
		if id:=w.Methods[name];id!=0{return id}
	}
	return 0
}
