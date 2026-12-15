package bytecode

import "fmt"

func (p *Program) validateOperand(inst Instruction, pc, count int) error {
	switch inst.Op {
	case Constant:
		if uint64(inst.Arg) >= uint64(len(p.Constants)) {
			return fmt.Errorf("constant index out of bounds")
		}
	case LoadRootMethod,LoadRootValue:
		if inst.Arg>=p.Slots{return fmt.Errorf("root method slot out of bounds")}
	case Load, Store, Bind, Reserve:
		if inst.Arg >= p.slotLimit(pc) {
			return fmt.Errorf("global slot out of bounds")
		}
	case Jump, JumpFalse, JumpTrue:
		if err:=validateForwardJump(inst.Arg,pc,count);err!=nil{return err}
		return p.validateJumpRegion(pc,int(inst.Arg))
	case JumpBack:
		if uint64(inst.Arg)>=uint64(pc){return fmt.Errorf("invalid backward jump target")}
		return p.validateJumpRegion(pc,int(inst.Arg))
	case LoopEnter,LoopReset,LoopLeave,ForEnter:
		if inst.Arg>=MaxSlots{return fmt.Errorf("loop marker out of bounds")}
	case ForNext:
		if inst.Arg>=p.slotLimit(pc){return fmt.Errorf("iteration slot out of bounds")}
	case RecordCapture, RecordCommit:
		return p.validateRecordPath(inst.Arg,p.slotLimit(pc))
	case RecordNew, RecordField:
		return p.validateRecordOperand(inst)
	case CollectionMember:
		if _,ok:=CollectionMemberSpec(inst.Arg); !ok { return fmt.Errorf("unknown collection member") }
	case Destructure:
		return p.validatePatternOperand(inst.Arg, p.slotLimit(pc))
	case Convert:
		if uint64(inst.Arg)>=uint64(len(p.TypeTargets)){return fmt.Errorf("conversion target index out of bounds")}
	case BuiltinValue:
		if _,ok:=BuiltinName(inst.Arg);!ok{return fmt.Errorf("unknown compiled builtin")}
	case MakeTemplate:
		if uint64(inst.Arg)>=uint64(len(p.Templates)){return fmt.Errorf("template index out of bounds")}
		for _,slot:=range p.Templates[inst.Arg].Captures{if slot>=p.slotLimit(pc){return fmt.Errorf("template capture slot out of bounds")}}
	case Call, MakeClosure, Specialize:
		if uint64(inst.Arg)>=uint64(len(p.Functions)){return fmt.Errorf("function index out of bounds")}
		fn:=p.Functions[inst.Arg]
		if inst.Op==Specialize&&fn.Template==0{return fmt.Errorf("specialization requires a generic template")}
		if inst.Op!=Specialize&&fn.Template!=0{return fmt.Errorf("specialized function requires template closure")}
		if inst.Op==Call&&(len(fn.Captures)!=0||len(fn.ByName)!=0||fn.Thunk){return fmt.Errorf("direct call requires an eager capture-free function")}
		if inst.Op==MakeClosure{
			for _,slot:=range fn.Captures{if slot>=p.slotLimit(pc){return fmt.Errorf("capture slot out of bounds")}}
		}
	case CallValue:
		if inst.Arg>=MaxStack{return fmt.Errorf("call arity exceeds stack limit")}
	case Halt,Return:
		return p.validateExit(inst.Op,pc)
	case Range:
		if inst.Arg<1||inst.Arg>3{return fmt.Errorf("invalid range argument count")}
	case Print:
		if inst.Arg > MaxStack { return fmt.Errorf("print arity exceeds stack limit") }
	case Array:
		if inst.Arg > MaxStack { return fmt.Errorf("array operand exceeds stack limit") }
	case HashMap, Tuple, Matrix:
		return validateCollectionSize(inst)
	default:
		return p.validateMatchInstruction(inst,pc)
	}
	return nil
}

func(p *Program) validateMatchInstruction(inst Instruction,pc int)error{
	switch inst.Op{
	case EnumNew:return p.validateEnumOperand(inst.Arg)
	case MatchPattern:return p.validateMatchOperand(inst.Arg,p.slotLimit(pc))
	default:return p.validateSessionInstruction(inst,pc)
	}
}

// Ordinary branches remain forward; explicit JumpBack represents loops.
func validateForwardJump(target uint32, pc, count int) error {
	if uint64(target) <= uint64(pc) || uint64(target) >= uint64(count) {
		return fmt.Errorf("invalid forward jump target")
	}
	return nil
}

func(p *Program) validateSessionInstruction(inst Instruction,pc int)error{
	if inst.Op==Input{
		if inst.Arg>1{return fmt.Errorf("invalid input arity")}
		return nil
	}
	if handled,err:=p.validateModuleInstruction(inst,pc);handled{return err}
	return p.validateExtendedUpdate(inst,pc)
}

func(p *Program) validateExit(op Opcode,pc int)error{
	if op==Halt && p.functionAt(pc)>=0{return fmt.Errorf("halt inside function")}
	if p.moduleAt(pc)>=0{return fmt.Errorf("halt or return inside module initializer")}
	return nil
}


func validateCollectionSize(inst Instruction) error {
	switch inst.Op {
	case Matrix:
		rows, cols := MatrixShape(inst.Arg)
		if !validLiteralCount(rows*cols) { return fmt.Errorf("invalid matrix dimensions") }
	case Tuple:
		if !validLiteralCount(inst.Arg) { return fmt.Errorf("tuple operand must be between 1 and stack limit") }
	case HashMap:
		if inst.Arg > MaxStack/2 { return fmt.Errorf("hash map operand exceeds stack limit") }
	}
	return nil
}

func validLiteralCount(n uint32) bool { return n != 0 && n <= MaxStack }
