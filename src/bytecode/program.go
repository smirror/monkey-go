package bytecode

import (
	"fmt"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

const MaxSlots = 4096
const MaxStack = 4096
const MaxCallDepth = 256

type Program struct {
	Version      uint16
	Code         []byte
	Constants    []Literal
	Spans        []token.Span
	CallNames    map[int]string // optional source spelling for entered call frames
	MacroSites   []MacroSite
	Slots        uint32
	Functions    []Function
	Templates    []Template
	TypeTargets  []*types.Type
	Patterns     []PatternPlan
	Records      []RecordPlan
	RecordPaths  []RecordPath
	Enums        []EnumPlan
	Matches      []MatchPlan
	DynamicPacks []DynamicPackPlan
	DynamicCalls []DynamicCallPlan
	Modules      []ModulePlan
}

func (p *Program) Validate() error {
	if err := p.validateHeader(); err != nil {
		return err
	}
	count := len(p.Code) / InstructionWidth
	if err := p.validateMacroSites(count); err != nil {
		return err
	}
	if err := p.validateFunctions(count); err != nil {
		return err
	}
	if err := p.validateModules(count); err != nil {
		return err
	}
	if err := p.validateCallNames(count); err != nil {
		return err
	}
	return p.validateInstructions(count)
}

func (p *Program) validateCallNames(count int) error {
	for pc, name := range p.CallNames {
		if pc < 0 || pc >= count || name == "" {
			return fmt.Errorf("invalid call site metadata")
		}
		inst, err := Decode(p.Code, pc)
		if err != nil || (inst.Op != Call && inst.Op != CallValue) {
			return fmt.Errorf("invalid call site instruction")
		}
	}
	return nil
}

func (p *Program) validateInstructions(count int) error {
	var deferFunctions []int
	for pc := 0; pc < count; pc++ {
		inst, err := Decode(p.Code, pc)
		if err != nil {
			return err
		}
		if err := p.validateOperand(inst, pc, count); err != nil {
			return err
		}
		if err := p.collectDeferFunction(pc, inst.Op, &deferFunctions); err != nil {
			return err
		}
		if pc == count-1 && inst.Op != Halt {
			return fmt.Errorf("program does not end with Halt")
		}
	}
	return p.validateDeferFunctions(deferFunctions)
}

func (p *Program) validateDeferFunctions(deferFunctions []int) error {
	for _, fn := range deferFunctions {
		if err := p.validateDeferScopes(p.Functions[fn]); err != nil {
			return err
		}
	}
	return nil
}
