package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Functions in this subset are immutable, top-level, monomorphic direct
// calls. A static binding ID is enough for recursive and earlier direct calls;
// reading captured values or escaping a function still produces a diagnostic.
func(c *compiler) functionDeclaration(node *ast.LetStatement,fn *ast.FunctionLiteral){
	root:=false
	for _,stmt:=range c.checked.Analysis.Program.Statements{if stmt==node{root=true;break}}
	id:=c.checked.Analysis.Declarations[node.Name]
	frame:=c.checked.Analysis.Functions[fn]
	typ:=c.checked.Analysis.Types[fn]
	if !root||id==0||frame==0||node.Mutable||node.Constant||
		len(fn.TypeParameters)!=0||typ.Kind()!=types.Function||!types.Concrete(typ){
		c.fail(node,"compiled function must be an immutable monomorphic top-level declaration")
		return
	}
	for _,p:=range fn.Parameters{if p.ByName{c.fail(p,"compiled function parameters must be eager");return}}
	if len(c.program.Functions)>=bytecode.MaxSlots{c.fail(node,"function table limit exceeded");return}
	if c.functions==nil{c.functions=make(map[semantic.BindingID]uint32)}
	index:=uint32(len(c.program.Functions))
	c.functions[id]=index
	skip:=c.emit(bytecode.Jump,0,node.Span())
	entry:=uint32(len(c.instructions))
	c.program.Functions=append(c.program.Functions,bytecode.Function{Entry:entry,Arity:uint32(len(fn.Parameters))})
	rootSlots,rootCount,rootLoops,rootNext:=c.slots,c.program.Slots,c.loops,c.nextLoop
	c.frame=frame
	c.slots=make(map[semantic.BindingID]uint32)
	c.program.Slots=0
	c.loops=nil
	c.nextLoop=0
	for _,p:=range fn.Parameters{if _,ok:=c.allocateSlot(p);!ok{break}}
	if c.failure==nil{c.block(fn.Body)}
	c.emit(bytecode.Return,0,fn.Body.Span())
	c.program.Functions[index].End=uint32(len(c.instructions))
	c.program.Functions[index].Slots=c.program.Slots
	c.frame=0
	c.slots,c.program.Slots,c.loops,c.nextLoop=rootSlots,rootCount,rootLoops,rootNext
	c.patch(skip)
	// Declaration value is discarded by the next top-level statement.
	c.constant(bytecode.Literal{Kind:types.Unit},node.Span())
}

func(c *compiler) directCall(node *ast.CallExpression,index uint32){
	if int(index)>=len(c.program.Functions)||uint32(len(node.Arguments))!=c.program.Functions[index].Arity{
		c.fail(node,"invalid checked direct call arity")
		return
	}
	for _,arg:=range node.Arguments{c.expression(arg)}
	c.emit(bytecode.Call,index,node.Span())
}
