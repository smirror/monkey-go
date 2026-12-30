package bytecode

import (
	"fmt"
	"monkey-go/src/types"
)

// EnumPlan stores a checked nominal layout, not a runtime value.
type EnumPlan struct {
	Layout  *types.Type
	Variant string
}

func (plan EnumPlan) Arity() (int, error) {
	if plan.Layout.Kind() != types.Enum || !types.Concrete(plan.Layout) {
		return 0, fmt.Errorf("invalid enum layout")
	}
	_, payload, ok := plan.Layout.VariantIndex(plan.Variant)
	if !ok || len(payload) > MaxStack {
		return 0, fmt.Errorf("invalid enum variant")
	}
	return len(payload), nil
}

// MatchPlan extends the irrefutable pattern instruction set. Literal
// operands are evaluated before matching and are indexed within this arm.
type MatchPlan struct {
	Steps    PatternPlan
	Literals uint32
}

func (p *Program) validateMatchTables() error {
	if len(p.Enums) > MaxSlots || len(p.Matches) > MaxSlots {
		return fmt.Errorf("match table limit exceeded")
	}
	for _, plan := range p.Enums {
		if _, err := plan.Arity(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Program) validateEnumOperand(index uint32) error {
	if uint64(index) >= uint64(len(p.Enums)) {
		return fmt.Errorf("enum plan index out of bounds")
	}
	return nil
}

func (p *Program) validateMatchOperand(index, slots uint32) error {
	if uint64(index) >= uint64(len(p.Matches)) {
		return fmt.Errorf("match plan index out of bounds")
	}
	plan := p.Matches[index]
	if plan.Literals >= MaxStack {
		return fmt.Errorf("match literal operand limit exceeded")
	}
	ctx := matchValidation{program: p, slots: slots, literals: plan.Literals, bindings: make(map[uint32]bool)}
	return plan.Steps.validateTree(ctx.childCount)
}

type matchValidation struct {
	program         *Program
	slots, literals uint32
	bindings        map[uint32]bool
}

func (v matchValidation) childCount(step PatternStep) (int, error) {
	switch step.Kind {
	case PatternEnum:
		if err := v.program.validateEnumOperand(step.Arg); err != nil {
			return 0, err
		}
		return v.program.Enums[step.Arg].Arity()
	case PatternLiteral:
		if step.Arg >= v.literals {
			return 0, fmt.Errorf("match literal index out of bounds")
		}
		return 0, nil
	case PatternNone:
		return 0, step.validateLeaf()
	case PatternSome, PatternOk, PatternErr:
		return 1, step.validateLeaf()
	default:
		return step.childCount(v.slots, v.bindings, v.program.Records)
	}
}
