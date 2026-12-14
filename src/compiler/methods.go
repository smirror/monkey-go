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
		c.declareGenericTemplate(node,fn,id,typ,c.checked.Analysis.Functions[fn])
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

func(c *compiler) methodCall(node *ast.CallExpression)bool{
	analysis:=c.checked.Analysis
	id:=analysis.MethodCalls[node]
	contract:=analysis.ConstraintCalls[node]
	if id==0 && contract==nil{return false}
	field:=methodField(node)
	if field==nil{c.fail(node,"invalid checked method call");return true}
	sig:=c.checked.CallSignature(node)
	sig=types.Substitute(sig,c.substitution)
	if sig.Kind()!=types.Function || !types.Concrete(sig){
		c.fail(node,"compiled method requires a concrete checked signature")
		return true
	}
	if !c.loadMethod(node,field,id,contract,sig){return true}
	c.expression(field.Left)
	for _,arg:=range node.Arguments{c.expression(arg)}
	pc:=c.emit(bytecode.CallValue,uint32(len(node.Arguments)+1),node.Span())
	if c.program.CallNames==nil{c.program.CallNames=make(map[int]string)}
	c.program.CallNames[pc]=field.Name.Literal
	return true
}

func methodField(node *ast.CallExpression)*ast.FieldExpression{
	target:=node.Function
	if index,ok:=target.(*ast.IndexExpression);ok{target=index.Left}
	field,_:=target.(*ast.FieldExpression)
	return field
}

func(c *compiler) loadMethod(node *ast.CallExpression,field *ast.FieldExpression,id semantic.BindingID,contract *types.Interface,sig *types.Type)bool{
	if contract!=nil{
		id=c.constraintMethod(field,contract)
		if id==0{return false}
		slot,ok:=c.methodSlots[id]
		if !ok{c.fail(node,"checked interface method is not available");return false}
		c.emit(bytecode.LoadRootMethod,slot,node.Span())
	}else{
		slot,ok:=c.slots[id]
		if !ok{c.fail(node,"checked method binding is not available");return false}
		c.emit(bytecode.Load,slot,node.Span())
	}
	if template,ok:=c.genericTemplates[id];ok{
		index,ok:=c.specialization(template,sig,node)
		if !ok{return false}
		c.emit(bytecode.Specialize,index,node.Span())
	}
	return true
}

func(c *compiler) constraintMethod(field *ast.FieldExpression,contract *types.Interface)semantic.BindingID{
	receiver:=c.nodeType(field.Left)
	if receiver.Kind()==types.Dynamic{
		c.fail(field,"compiled dynamic interface dispatch requires interpreter")
		return 0
	}
	for _,w:=range c.checked.Analysis.ConstraintWitnesses{
		if !types.Equal(w.Argument,receiver){continue}
		if !contract.Includes(w.Contract){continue}
		if id:=w.Methods[field.Name.Literal];id!=0{return id}
	}
	c.fail(field,"compiled interface dispatch requires a local concrete witness")
	return 0
}
