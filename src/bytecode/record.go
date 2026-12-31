package bytecode

import (
	"fmt"
	"monkey-go/src/types"
)

// RecordPlan identifies a concrete nominal layout and fields in source order.
// Constructors use all fields; reads and patterns may select a subset.
type RecordPlan struct {
	Layout *types.Type
	Fields []string
}

func (p *Program) validateRecords() error {
	if len(p.Records) > MaxSlots {
		return fmt.Errorf("record table limit exceeded")
	}
	for _, plan := range p.Records {
		if err := plan.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (plan RecordPlan) validate() error {
	if !ValidRecordLayout(plan.Layout) && !plan.Layout.IsModuleNamespace() {
		return fmt.Errorf("invalid nominal record layout")
	}
	if err := plan.validateSize(); err != nil {
		return err
	}
	return plan.validateFields()
}

// ValidRecordLayout is shared by compiler and bytecode validation.
func ValidRecordLayout(layout *types.Type) bool {
	return layout.Kind() == types.Struct && !layout.IsModuleNamespace() && types.Concrete(layout)
}

func (plan RecordPlan) validateSize() error {
	if len(plan.Fields) > MaxStack || len(plan.Layout.Fields()) > MaxStack {
		return fmt.Errorf("record field limit exceeded")
	}
	return nil
}

func (plan RecordPlan) validateFields() error {
	seen := make(map[string]bool)
	for _, name := range plan.Fields {
		_, _, ok := plan.Layout.FieldIndex(name)
		if !ok || seen[name] {
			return fmt.Errorf("invalid or duplicate record field")
		}
		seen[name] = true
	}
	return nil
}

func (p *Program) validateRecordOperand(inst Instruction) error {
	if uint64(inst.Arg) >= uint64(len(p.Records)) {
		return fmt.Errorf("record plan index out of bounds")
	}
	plan := p.Records[inst.Arg]
	switch inst.Op {
	case RecordNew:
		if plan.Layout.IsModuleNamespace() {
			return fmt.Errorf("module namespace construction requires module initialization")
		}
		if len(plan.Fields) != len(plan.Layout.Fields()) {
			return fmt.Errorf("incomplete record constructor")
		}
	case RecordField:
		if len(plan.Fields) != 1 {
			return fmt.Errorf("record read requires one field")
		}
	}
	return nil
}
