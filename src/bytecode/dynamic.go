package bytecode

import (
	"fmt"
	"monkey-go/src/types"
)

type DynamicPackPlan struct {
	Layout   *types.Type
	Contract *types.Interface
}

type DynamicCallPlan struct {
	Contract *types.Interface
	Name     string
}

func (p *Program) validateDynamicTables() error {
	if len(p.DynamicPacks) > MaxSlots || len(p.DynamicCalls) > MaxSlots {
		return fmt.Errorf("dynamic table limit exceeded")
	}
	for _, plan := range p.DynamicPacks {
		if !plan.Valid() {
			return fmt.Errorf("invalid dynamic pack descriptor")
		}
	}
	for _, plan := range p.DynamicCalls {
		if plan.Contract == nil {
			return fmt.Errorf("missing dynamic contract")
		}
		if _, ok := plan.Contract.Method(plan.Name); !ok {
			return fmt.Errorf("invalid dynamic method")
		}
	}
	return nil
}

func (plan DynamicPackPlan) Valid() bool {
	if plan.Contract == nil || !types.Concrete(plan.Layout) {
		return false
	}
	switch plan.Layout.Kind() {
	case types.Struct, types.Enum, types.Defined:
		return !plan.Layout.IsModuleNamespace() && len(plan.Contract.Methods()) < MaxStack
	default:
		return types.ValidIntrinsicImpl(plan.Layout, plan.Contract)
	}
}

// Intrinsic implementations use the closed operation table, so only
// nominal receivers push closures before DynamicPack.
func (plan DynamicPackPlan) WitnessMethods() []types.Requirement {
	if types.IntrinsicReceiver(plan.Layout) {
		return nil
	}
	return plan.Contract.Methods()
}

func (p *Program) validateDynamicInstruction(inst Instruction) error {
	switch inst.Op {
	case DynamicPack:
		if uint64(inst.Arg) >= uint64(len(p.DynamicPacks)) {
			return fmt.Errorf("dynamic pack index out of bounds")
		}
	case DynamicResolve:
		if uint64(inst.Arg) >= uint64(len(p.DynamicCalls)) {
			return fmt.Errorf("dynamic call index out of bounds")
		}
	}
	return nil
}
