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

// Slots remain unboxed until captured. A declaration/iteration replaces
// the slot, while assignment updates its current cell. Escaped closures
// therefore share mutations without sharing subsequent shadow bindings.
type bindingCell struct{value object.Object}
func(*bindingCell) Type()object.ObjectType{return "VM_BINDING_CELL"}
func(*bindingCell) Inspect()string{return "<internal binding>"}

type compiledClosure struct{
	index uint32
	captures []*bindingCell
}
func(*compiledClosure) Type()object.ObjectType{return object.FUNCTION_OBJ}
func(*compiledClosure) Inspect()string{return "<compiled function>"}

type deferredClosure struct{closure *compiledClosure}
func(*deferredClosure) Type()object.ObjectType{return "VM_DEFERRED_ARGUMENT"}
func(*deferredClosure) Inspect()string{return "<deferred argument>"}

func(m *machine) makeClosure(index uint32)*object.Error{
	if uint64(index)>=uint64(len(m.program.Functions)){return invalid("function index out of bounds")}
	fn:=m.program.Functions[index]
	closure:=&compiledClosure{index:index,captures:make([]*bindingCell,len(fn.Captures))}
	for i,slot:=range fn.Captures{
		if uint64(slot)>=uint64(len(m.globals)){return invalid("capture slot out of bounds")}
		value:=m.globals[slot]
		if value==nil{return invalid("uninitialized captured binding")}
		cell,ok:=value.(*bindingCell)
		if !ok{cell=&bindingCell{value:value};m.globals[slot]=cell}
		closure.captures[i]=cell
	}
	if fn.Thunk{return m.push(&deferredClosure{closure:closure})}
	return m.push(closure)
}

func(m *machine) call(index uint32)*object.Error{
	if uint64(index)>=uint64(len(m.program.Functions)){return invalid("function index out of bounds")}
	fn:=m.program.Functions[index]
	if len(fn.Captures)!=0||len(fn.ByName)!=0||fn.Thunk{return invalid("direct call requires eager capture-free function")}
	args,err:=m.take(fn.Arity);if err!=nil{return err}
	return m.enterClosure(&compiledClosure{index:index},args)
}

func(m *machine) callValue(arity uint32)*object.Error{
	if arity>=bytecode.MaxStack{return invalid("call arity exceeds stack limit")}
	values,err:=m.take(arity+1);if err!=nil{return err}
	fn,ok:=values[0].(*compiledClosure)
	if !ok{return invalid("call requires a compiled function")}
	return m.enterClosure(fn,values[1:])
}

func(m *machine) enterClosure(closure *compiledClosure,args []object.Object)*object.Error{
	if len(m.calls)>=bytecode.MaxCallDepth{return invalid("call stack overflow")}
	if closure==nil||uint64(closure.index)>=uint64(len(m.program.Functions)){return invalid("invalid function closure")}
	fn:=m.program.Functions[closure.index]
	if uint64(len(args))!=uint64(fn.Arity)||len(closure.captures)!=len(fn.Captures){return invalid("function arity or capture mismatch")}
	for i,arg:=range args{
		_,delayed:=arg.(*deferredClosure)
		if delayed!=(len(fn.ByName)!=0&&fn.ByName[i]){return invalid("argument evaluation mode mismatch")}
	}
	locals:=make([]object.Object,fn.Slots)
	copy(locals,args)
	for i,cell:=range closure.captures{locals[int(fn.Arity)+i]=cell}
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
