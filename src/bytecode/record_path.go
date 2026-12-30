package bytecode

import (
	"fmt"
	"monkey-go/src/types"
)

// RecordPath contains a root frame slot and single-field record plans.
type RecordPath struct {
	Slot  uint32
	Steps []uint32
}

func (p *Program) validateRecordPath(index, slots uint32) error {
	if uint64(index) >= uint64(len(p.RecordPaths)) {
		return fmt.Errorf("record path index out of bounds")
	}
	path := p.RecordPaths[index]
	if path.Slot >= slots || !path.validSize() {
		return fmt.Errorf("invalid record path layout")
	}
	return p.validateRecordSteps(path.Steps)
}

func (p *Program) validateRecordSteps(steps []uint32) error {
	var previous *types.Type
	for _, index := range steps {
		if err := p.validateRecordOperand(Instruction{Op: RecordField, Arg: index}); err != nil {
			return err
		}
		plan := p.Records[index]
		if previous != nil && !types.Equal(previous, plan.Layout) {
			return fmt.Errorf("inconsistent record path")
		}
		_, previous, _ = plan.Layout.FieldIndex(plan.Fields[0])
	}
	return nil
}

func (path RecordPath) validSize() bool {
	return len(path.Steps) > 0 && len(path.Steps) <= MaxStack
}
