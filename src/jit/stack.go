package jit

import (
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
	"slices"
)

// Acyclic control flow permits one forward pass. Every reachable join must
// have exactly the same stack shape and kinds. No unchecked native stack
// access or type coercion is emitted.
const maxInstructions = 2048

type checkedCode struct {
	instructions []bytecode.Instruction
	stacks [][]types.Kind
	reachable []bool
	maxDepth int
}

func analyze(program *bytecode.Program) (*checkedCode, error) {
	if err := program.Validate(); err != nil {
		return nil, err
	}
	count := len(program.Code)/bytecode.InstructionWidth
	if count > maxInstructions || len(program.Functions)!=0 || len(program.Templates)!=0 || program.Slots!=0 {
		return nil, fmt.Errorf("JIT subset: no functions, templates or bindings; at most %d instructions", maxInstructions)
	}
	c := &checkedCode{instructions:make([]bytecode.Instruction,count),stacks:make([][]types.Kind,count),reachable:make([]bool,count)}
	for pc:=0; pc<count; pc++ {
		inst,err:=bytecode.Decode(program.Code,pc)
		if err!=nil {return nil,err}
		switch inst.Op {
		case bytecode.Constant:
			l:=program.Constants[inst.Arg]
			if l.Descriptor!=nil || (l.Kind!=types.Integer && l.Kind!=types.Boolean && l.Kind!=types.Unit) {
				return nil,fmt.Errorf("JIT subset: unsupported constant at %d",pc)
			}
		case bytecode.Pop,bytecode.Binary,bytecode.Negate,bytecode.Not,bytecode.Jump,bytecode.JumpFalse,bytecode.JumpTrue,bytecode.Halt,bytecode.Return:
		default:
			return nil,fmt.Errorf("JIT subset: unsupported opcode %d at %d",inst.Op,pc)
		}
		c.instructions[pc]=inst
	}
	c.reachable[0]=true
	for pc,inst:=range c.instructions {
		if !c.reachable[pc]{continue}
		stack:=slices.Clone(c.stacks[pc])
		next,terminal,err:=transfer(program,inst,stack)
		if err!=nil{return nil,fmt.Errorf("JIT stack at %d: %w",pc,err)}
		if len(next)>bytecode.MaxStack{return nil,fmt.Errorf("JIT stack limit")}
		c.maxDepth=max(c.maxDepth,len(stack),len(next))
		if terminal{continue}
		targets:=[]int{pc+1}
		if inst.Op==bytecode.Jump {targets=[]int{int(inst.Arg)}}
		if inst.Op==bytecode.JumpFalse||inst.Op==bytecode.JumpTrue{targets=append(targets,int(inst.Arg))}
		for _,target:=range targets {
			if target<=pc||target>=count{return nil,fmt.Errorf("JIT invalid successor at %d",pc)}
			if c.reachable[target]&&!slices.Equal(c.stacks[target],next){return nil,fmt.Errorf("JIT incompatible stack join at %d",target)}
			c.reachable[target]=true
			c.stacks[target]=slices.Clone(next)
		}
	}
	return c,nil
}

func transfer(p *bytecode.Program, inst bytecode.Instruction, stack []types.Kind)([]types.Kind,bool,error){
	n:=len(stack)
	switch inst.Op {
	case bytecode.Constant:
		return append(stack,p.Constants[inst.Arg].Kind),false,nil
	case bytecode.Jump:
		return stack,false,nil
	case bytecode.Halt:
		if n>1{return nil,false,fmt.Errorf("unbalanced halt")}
		return stack,true,nil
	case bytecode.Return:
		if n==0{return nil,false,fmt.Errorf("return underflow")}
		return stack,true,nil
	}
	if n==0{return nil,false,fmt.Errorf("stack underflow")}
	top:=stack[n-1]
	switch inst.Op {
	case bytecode.Pop:
		return stack[:n-1],false,nil
	case bytecode.JumpFalse,bytecode.JumpTrue:
		if top!=types.Boolean{return nil,false,fmt.Errorf("condition requires Bool")}
		return stack[:n-1],false,nil
	case bytecode.Negate:
		if top!=types.Integer{return nil,false,fmt.Errorf("negation requires i64")}
		return stack,false,nil
	case bytecode.Not:
		if top!=types.Boolean{return nil,false,fmt.Errorf("not requires Bool")}
		return stack,false,nil
	case bytecode.Binary:
		if n<2{return nil,false,fmt.Errorf("binary underflow")}
		left:=stack[n-2]
		symbol,_:=bytecode.BinarySymbol(inst.Arg)
		switch symbol {
		case "==","!=":
			if left!=top|| (top!=types.Integer&&top!=types.Boolean&&top!=types.Unit){return nil,false,fmt.Errorf("unsupported equality")}
			stack[n-2]=types.Boolean
		case "<",">","<=",">=":
			if left!=types.Integer||top!=types.Integer{return nil,false,fmt.Errorf("comparison requires i64")}
			stack[n-2]=types.Boolean
		default:
			if left!=types.Integer||top!=types.Integer{return nil,false,fmt.Errorf("arithmetic requires i64")}
		}
		return stack[:n-1],false,nil
	default:
		return nil,false,fmt.Errorf("unsupported transfer")
	}
}
