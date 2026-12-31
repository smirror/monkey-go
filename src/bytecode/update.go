package bytecode

import "fmt"

func (p *Program) validateExtendedUpdate(inst Instruction, pc int) error {
	switch inst.Op {
	case UpdateBegin, UpdateCommit:
		if inst.Arg >= p.slotLimit(pc) {
			return fmt.Errorf("update root slot out of bounds")
		}
	case UpdateField:
		return p.validateRecordOperand(Instruction{Op: RecordField, Arg: inst.Arg})
	case UpdateIndex:
		if inst.Arg > 1 {
			return fmt.Errorf("invalid update insertion flag")
		}
	default:
		return p.validateDynamicInstruction(inst)
	}
	return nil
}
