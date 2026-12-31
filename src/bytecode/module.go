package bytecode

import (
	"fmt"
	"monkey-go/src/types"
	"sort"
)

// ModulePlan describes an isolated root initialization region and its
// globally allocated lexical slots. Entry follows a jump over the region.
type ModulePlan struct {
	Layout             *types.Type
	Entry, End         uint32
	FirstSlot, EndSlot uint32
}

func (p *Program) validateModules(count int) error {
	if len(p.Modules) > MaxSlots {
		return fmt.Errorf("module table limit exceeded")
	}
	seen := make(map[types.ID]bool)
	var lastEnd, lastSlot uint32
	for i, plan := range p.Modules {
		if err := p.validateModulePlan(plan, uint32(i), count); err != nil {
			return err
		}
		if plan.Entry <= lastEnd || plan.FirstSlot < lastSlot {
			return fmt.Errorf("overlapping module regions or duplicate module identity")
		}
		if seen[plan.Layout.ID()] {
			return fmt.Errorf("overlapping module regions or duplicate module identity")
		}
		lastEnd, lastSlot = plan.End, plan.EndSlot
		seen[plan.Layout.ID()] = true
	}
	return nil
}

func (p *Program) validateModulePlan(plan ModulePlan, index uint32, count int) error {
	if !plan.Layout.IsModuleNamespace() || !types.Concrete(plan.Layout) {
		return fmt.Errorf("invalid module namespace layout")
	}
	if !plan.validCodeRegion(count) {
		return fmt.Errorf("invalid module code region")
	}
	if plan.FirstSlot > plan.EndSlot || plan.EndSlot > p.Slots {
		return fmt.Errorf("invalid module slot range")
	}
	return p.validateModuleBoundary(plan, index)
}

func (plan ModulePlan) validCodeRegion(count int) bool {
	if plan.Entry == 0 {
		return false
	}
	return plan.Entry < plan.End && uint64(plan.End) < uint64(count)
}

func (p *Program) validateModuleBoundary(plan ModulePlan, index uint32) error {
	if err := p.validateModuleEndpoints(plan, index); err != nil {
		return err
	}
	for _, fn := range p.Functions {
		if overlapsFunction(plan, fn) {
			return fmt.Errorf("module overlaps function region")
		}
	}
	return nil
}

func overlapsFunction(plan ModulePlan, fn Function) bool {
	return fn.Entry < plan.End && plan.Entry < fn.End
}

func (p *Program) validateModuleEndpoints(plan ModulePlan, index uint32) error {
	if !p.matchesInstruction(int(plan.Entry)-1, Jump, plan.End) {
		return fmt.Errorf("module region requires a root jump over its body")
	}
	if !p.matchesInstruction(int(plan.End)-1, ModuleFinish, index) {
		return fmt.Errorf("module region must finish with its own module boundary")
	}
	return nil
}

func (p *Program) matchesInstruction(pc int, op Opcode, arg uint32) bool {
	inst, err := Decode(p.Code, pc)
	if err != nil {
		return false
	}
	return inst.Op == op && inst.Arg == arg
}

func (p *Program) moduleAt(pc int) int {
	i := sort.Search(len(p.Modules), func(i int) bool { return uint64(p.Modules[i].End) > uint64(pc) })
	if i < len(p.Modules) && uint64(p.Modules[i].Entry) <= uint64(pc) {
		return i
	}
	return -1
}

func (p *Program) validateModuleInstruction(inst Instruction, pc int) (bool, error) {
	switch inst.Op {
	case ModuleImport, ModuleFinish:
		if uint64(inst.Arg) >= uint64(len(p.Modules)) {
			return true, fmt.Errorf("module plan index out of bounds")
		}
		if inst.Op == ModuleFinish && pc != int(p.Modules[inst.Arg].End)-1 {
			return true, fmt.Errorf("module finish outside initializer boundary")
		}
		return true, nil
	default:
		return false, nil
	}
}
