package jit

import (
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
	"strings"
)

const header = `@fmt_int = private unnamed_addr constant [10 x i8] c"i64:%lld\0A\00"
@fmt_bool = private unnamed_addr constant [11 x i8] c"bool:%lld\0A\00"
@fmt_unit = private unnamed_addr constant [6 x i8] c"unit\0A\00"
@fmt_none = private unnamed_addr constant [6 x i8] c"none\0A\00"
declare i32 @printf(ptr, ...)
declare {i64, i1} @llvm.sadd.with.overflow.i64(i64, i64)
declare {i64, i1} @llvm.ssub.with.overflow.i64(i64, i64)
declare {i64, i1} @llvm.smul.with.overflow.i64(i64, i64)
define i32 @main() {
entry:
`

type emitter struct { strings.Builder }

func(e *emitter) line(format string,args ...any){fmt.Fprintf(&e.Builder,format+"\n",args...)}
func lowerProgram(program *bytecode.Program)(string,error){
	c,err:=analyze(program)
	if err!=nil{return "",err}
	e:=&emitter{}
	e.WriteString(header)
	for i:=0;i<c.maxDepth;i++{e.line("  %%s%d = alloca i64",i)}
	e.line("  br label %%pc0")
	for pc,inst:=range c.instructions{
		if !c.reachable[pc]{continue}
		e.line("pc%d:",pc)
		e.instruction(program,pc,inst,c.stacks[pc])
	}
	e.WriteString("overflow:\n  ret i32 101\ndivzero:\n  ret i32 102\nmodzero:\n  ret i32 103\n}\n")
	return e.String(),nil
}
func(e *emitter) load(pc,slot int,name string)string{
	value:=fmt.Sprintf("%%v%d_%s",pc,name)
	e.line("  %s = load i64, ptr %%s%d",value,slot)
	return value
}
func(e *emitter) store(slot int,value string){e.line("  store i64 %s, ptr %%s%d",value,slot)}
func(e *emitter) next(pc int){e.line("  br label %%pc%d",pc+1)}
func(e *emitter) instruction(p *bytecode.Program,pc int,inst bytecode.Instruction,stack []types.Kind){
	n:=len(stack)
	switch inst.Op{
	case bytecode.Constant:
		l:=p.Constants[inst.Arg]
		v:=l.Integer
		if l.Kind!=types.Integer{v=0;if l.Kind==types.Boolean&&l.Bool{v=1}}
		e.store(n,fmt.Sprint(v));e.next(pc)
	case bytecode.Pop:
		e.next(pc)
	case bytecode.Jump:
		e.line("  br label %%pc%d",inst.Arg)
	case bytecode.JumpFalse,bytecode.JumpTrue:
		value:=e.load(pc,n-1,"cond")
		e.line("  %%cond%d = icmp ne i64 %s, 0",pc,value)
		yes,no:=pc+1,int(inst.Arg)
		if inst.Op==bytecode.JumpTrue{yes,no=no,yes}
		e.line("  br i1 %%cond%d, label %%pc%d, label %%pc%d",pc,yes,no)
	case bytecode.Negate:
		e.checkedArithmetic(pc,n-1,"ssub","0",e.load(pc,n-1,"rhs"))
	case bytecode.Not:
		value:=e.load(pc,n-1,"rhs")
		e.line("  %%not%d = xor i64 %s, 1",pc,value)
		e.store(n-1,fmt.Sprintf("%%not%d",pc));e.next(pc)
	case bytecode.Binary:
		left,right:=e.load(pc,n-2,"lhs"),e.load(pc,n-1,"rhs")
		op,_:=bytecode.BinarySymbol(inst.Arg)
		switch op{
		case "+","-","*":
			e.checkedArithmetic(pc,n-2,map[string]string{"+":"sadd","-":"ssub","*":"smul"}[op],left,right)
		case "/","%":
			e.division(pc,n-2,op,left,right)
		default:
			pred:=map[string]string{"==":"eq","!=":"ne","<":"slt",">":"sgt","<=":"sle",">=":"sge"}[op]
			e.line("  %%cmp%d = icmp %s i64 %s, %s",pc,pred,left,right)
			e.line("  %%bool%d = zext i1 %%cmp%d to i64",pc,pc)
			e.store(n-2,fmt.Sprintf("%%bool%d",pc));e.next(pc)
		}
	case bytecode.Halt,bytecode.Return:
		e.finish(pc,stack)
	}
}

func(e *emitter) checkedArithmetic(pc,slot int,op,left,right string){
	e.line("  %%pair%d = call {i64, i1} @llvm.%s.with.overflow.i64(i64 %s, i64 %s)",pc,op,left,right)
	e.line("  %%res%d = extractvalue {i64, i1} %%pair%d, 0",pc,pc)
	e.line("  %%ov%d = extractvalue {i64, i1} %%pair%d, 1",pc,pc)
	e.line("  br i1 %%ov%d, label %%overflow, label %%ok%d",pc,pc)
	e.line("ok%d:",pc)
	e.store(slot,fmt.Sprintf("%%res%d",pc));e.next(pc)
}

// Never execute sdiv/srem with zero or with a poison-producing signed
// minimum/-1 pair. Monkey's remainder for that pair is zero.
func(e *emitter) division(pc,slot int,op,left,right string){
	e.line("  %%zero%d = icmp eq i64 %s, 0",pc,right)
	zero:="divzero";if op=="%"{zero="modzero"}
	e.line("  br i1 %%zero%d, label %%%s, label %%nonzero%d",pc,zero,pc)
	e.line("nonzero%d:",pc)
	e.line("  %%min%d = icmp eq i64 %s, -9223372036854775808",pc,left)
	e.line("  %%minus%d = icmp eq i64 %s, -1",pc,right)
	e.line("  %%special%d = and i1 %%min%d, %%minus%d",pc,pc,pc)
	if op=="/"{
		e.line("  br i1 %%special%d, label %%overflow, label %%divok%d",pc,pc)
		e.line("divok%d:",pc)
		e.line("  %%quot%d = sdiv i64 %s, %s",pc,left,right)
	}else{
		e.line("  %%safe%d = select i1 %%special%d, i64 1, i64 %s",pc,pc,right)
		e.line("  %%quot%d = srem i64 %s, %%safe%d",pc,left,pc)
	}
	e.store(slot,fmt.Sprintf("%%quot%d",pc));e.next(pc)
}

func(e *emitter) finish(pc int,stack []types.Kind){
	n:=len(stack)
	switch{
	case n==0:
		e.line("  call i32 (ptr, ...) @printf(ptr @fmt_none)")
	case stack[n-1]==types.Unit:
		e.line("  call i32 (ptr, ...) @printf(ptr @fmt_unit)")
	default:
		value:=e.load(pc,n-1,"result")
		format:="fmt_int";if stack[n-1]==types.Boolean{format="fmt_bool"}
		e.line("  call i32 (ptr, ...) @printf(ptr @%s, i64 %s)",format,value)
	}
	e.line("  ret i32 0")
}
