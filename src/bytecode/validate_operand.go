package bytecode

import "fmt"

func (p *Program) validateOperand(inst Instruction, pc, count int) error {
	switch inst.Op {
	case Constant:
		if uint64(inst.Arg) >= uint64(len(p.Constants)) {
			return fmt.Errorf("constant index out of bounds")
		}
	case Load, Store:
		if inst.Arg >= p.Slots {
			return fmt.Errorf("global slot out of bounds")
		}
	case Jump, JumpFalse, JumpTrue:
		return validateForwardJump(inst.Arg, pc, count)
	case JumpBack:
		if uint64(inst.Arg)>=uint64(pc){return fmt.Errorf("invalid backward jump target")}
	case LoopEnter,LoopReset,LoopLeave,ForEnter:
		if inst.Arg>=MaxSlots{return fmt.Errorf("loop marker out of bounds")}
	case ForNext:
		if inst.Arg>=p.Slots{return fmt.Errorf("iteration slot out of bounds")}
	case Range:
		if inst.Arg<1||inst.Arg>3{return fmt.Errorf("invalid range argument count")}
	case HashMap:
		if inst.Arg > MaxStack/2 {
			return fmt.Errorf("hash map operand exceeds stack limit")
		}
	case Array:
		if inst.Arg > MaxStack {
			return fmt.Errorf("array operand exceeds stack limit")
		}
	}
	return nil
}

// Ordinary branches remain forward; explicit JumpBack represents loops.
func validateForwardJump(target uint32, pc, count int) error {
	if uint64(target) <= uint64(pc) || uint64(target) >= uint64(count) {
		return fmt.Errorf("invalid forward jump target")
	}
	return nil
}
