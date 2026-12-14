package compiler

import(
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func(c *compiler) enumPlan(site ast.Node,layout *types.Type,name string,arity int)(uint32,bool){
	plan:=bytecode.EnumPlan{Layout:layout,Variant:name}
	count,err:=plan.Arity()
	if err!=nil || count!=arity{
		c.fail(site,"invalid checked enum constructor or pattern")
		return 0,false
	}
	if len(c.program.Enums)>=bytecode.MaxSlots{
		c.fail(site,"enum plan limit exceeded")
		return 0,false
	}
	index:=uint32(len(c.program.Enums))
	c.program.Enums=append(c.program.Enums,plan)
	return index,true
}

func(c *compiler) constructorCall(node *ast.CallExpression)bool{
	field,ok:=node.Function.(*ast.FieldExpression)
	if !ok{return false}
	return c.constructor(field,node.Arguments,node.Span())
}

func(c *compiler) constructor(field *ast.FieldExpression,args []ast.Expression,span token.Span)bool{
	if !c.checked.Analysis.TypeMembers[field]{return false}
	if tag:=ast.TaggedConstructor(field);tag!=""{
		return c.taggedConstructor(field,tag,args,span)
	}
	layout:=c.nodeType(field)
	if layout.Kind()!=types.Enum{return false}
	index,ok:=c.enumPlan(field,layout,field.Name.Literal,len(args))
	if !ok{return true}
	for _,arg:=range args{c.expression(arg)}
	c.emit(bytecode.EnumNew,index,span)
	return true
}

func(c *compiler) taggedConstructor(field *ast.FieldExpression,tag string,args []ast.Expression,span token.Span)bool{
	operand,ok:=bytecode.BuiltinOperand(tag)
	if !ok{c.fail(field,"invalid checked tagged constructor");return true}
	c.emit(bytecode.BuiltinValue,operand,span)
	for _,arg:=range args{c.expression(arg)}
	c.emit(bytecode.CallValue,uint32(len(args)),span)
	return true
}
