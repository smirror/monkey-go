package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
)

type callFrame struct{
	pc int
	slots []object.Object
	stack []object.Object
	loops []loopFrame
}

func(m *machine) call(index uint32)*object.Error{
	if len(m.calls)>=bytecode.MaxCallDepth{return invalid("call stack overflow")}
	if uint64(index)>=uint64(len(m.program.Functions)){return invalid("function index out of bounds")}
	fn:=m.program.Functions[index]
	args,err:=m.take(fn.Arity)
	if err!=nil{return err}
	locals:=make([]object.Object,fn.Slots)
	copy(locals,args)
	clear(args)
	m.calls=append(m.calls,callFrame{pc:m.pc,slots:m.globals,stack:m.stack,loops:m.loops})
	m.pc=int(fn.Entry)
	m.globals=locals
	m.stack=nil
	m.loops=nil
	return nil
}

func(m *machine) returnFromCall()*object.Error{
	values,err:=m.take(1)
	if err!=nil{return err}
	value:=values[0]
	i:=len(m.calls)-1
	caller:=m.calls[i]
	m.calls[i]=callFrame{}
	m.calls=m.calls[:i]
	m.pc=caller.pc
	m.globals=caller.slots
	m.stack=caller.stack
	m.loops=caller.loops
	return m.push(value)
}
