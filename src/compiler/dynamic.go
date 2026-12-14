package compiler

import(
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func(c *compiler) packDynamic(node ast.Expression)bool{
	if node==c.unpacked{return false}
	source,target:=c.checked.DynamicCoercion(node)
	if target==nil{return false}
	source=types.Substitute(source,c.substitution)
	contract:=target.DynamicContract()
	if source.Kind()==types.Dynamic{
		c.unpackedExpression(node,source)
		return true
	}
	plan:=bytecode.DynamicPackPlan{Layout:source,Contract:contract}
	if !plan.Valid(){c.fail(node,"invalid compiled dynamic pack");return true}
	if len(c.program.DynamicPacks)>=bytecode.MaxSlots{c.fail(node,"dynamic pack table limit exceeded");return true}
	c.unpackedExpression(node,source)
	for _,method:=range contract.Methods(){
		if !c.loadDynamicWitness(node,plan,method){return true}
	}
	index:=uint32(len(c.program.DynamicPacks))
	c.program.DynamicPacks=append(c.program.DynamicPacks,plan)
	c.emit(bytecode.DynamicPack,index,node.Span())
	return true
}

func(c *compiler) unpackedExpression(node ast.Expression,source *types.Type){
	old,oldType:=c.unpacked,c.unpackedType
	c.unpacked,c.unpackedType=node,source
	c.expression(node)
	c.unpacked,c.unpackedType=old,oldType
}

func(c *compiler) loadDynamicWitness(node ast.Node,plan bytecode.DynamicPackPlan,method types.Requirement)bool{
	id:=c.witnessMethod(plan.Layout,plan.Contract,method.Name)
	slot,ok:=c.methodSlots[id]
	if !ok{c.fail(node,"dynamic pack requires a local checked witness");return false}
	c.emit(bytecode.LoadRootMethod,slot,node.Span())
	if template,ok:=c.genericTemplates[id];ok{
		params:=append([]types.Parameter{{Type:plan.Layout}},method.Signature.Parameters()...)
		sig,err:=types.Callable(params,method.Signature.Arguments()[0])
		if err!=nil{c.fail(node,"invalid dynamic witness signature");return false}
		index,ok:=c.specialization(template,sig,node)
		if !ok{return false}
		c.emit(bytecode.Specialize,index,node.Span())
	}
	return true
}

func(c *compiler) dynamicMethod(site checkedMethodSite)bool{
	receiver:=c.nodeType(site.field.Left)
	if receiver.Kind()!=types.Dynamic{return false}
	if site.contract==nil{c.fail(site.node,"missing dynamic method contract");return true}
	if len(c.program.DynamicCalls)>=bytecode.MaxSlots{c.fail(site.node,"dynamic call table limit exceeded");return true}
	index:=uint32(len(c.program.DynamicCalls))
	c.program.DynamicCalls=append(c.program.DynamicCalls,bytecode.DynamicCallPlan{Contract:site.contract,Name:site.field.Name.Literal})
	c.expression(site.field.Left)
	c.emit(bytecode.DynamicResolve,index,site.field.Span())
	for _,arg:=range site.node.Arguments{c.expression(arg)}
	pc:=c.emit(bytecode.CallValue,uint32(len(site.node.Arguments)+1),site.node.Span())
	if c.program.CallNames==nil{c.program.CallNames=make(map[int]string)}
	c.program.CallNames[pc]=site.field.Name.Literal
	return true
}
