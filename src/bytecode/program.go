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
	Version uint16
	Code []byte
	Constants []Literal
	Spans []token.Span
	CallNames map[int]string // optional source spelling for entered call frames
	MacroSites []MacroSite
	Slots uint32
	Functions []Function
	Templates []Template
	TypeTargets []*types.Type
	Patterns []PatternPlan
	Records []RecordPlan
	RecordPaths []RecordPath
	Enums []EnumPlan
	Matches []MatchPlan
	DynamicPacks []DynamicPackPlan
	DynamicCalls []DynamicCallPlan
	Modules []ModulePlan
}

func (p *Program) Validate() error {
	if err := p.validateHeader(); err != nil {
		return err
	}
	count := len(p.Code)/InstructionWidth
	if err:=p.validateMacroSites(count);err!=nil{return err}
	if err:=p.validateFunctions(count);err!=nil{return err}
	if err:=p.validateModules(count);err!=nil{return err}
	for pc,name:=range p.CallNames{
		if pc<0||pc>=count||name==""{return fmt.Errorf("invalid call site metadata")}
		inst,err:=Decode(p.Code,pc)
		if err!=nil||(inst.Op!=Call&&inst.Op!=CallValue){return fmt.Errorf("invalid call site instruction")}
	}
	var deferFunctions []int
	for pc := 0; pc < count; pc++ {
		inst, err := Decode(p.Code, pc)
		if err != nil {
			return err
		}
		if err := p.validateOperand(inst, pc, count); err != nil {
			return err
		}
		switch inst.Op {
		case OpDeferEnter, OpDeferLeave, OpDefer:
			fn := p.functionAt(pc)
			if fn < 0 {
				return fmt.Errorf("defer requires a function block")
			}
			if inst.Op == OpDefer && !p.deferredInvocation(pc+1) {
				return fmt.Errorf("defer requires an immediately following call")
			}
			if len(deferFunctions) == 0 || deferFunctions[len(deferFunctions)-1] != fn {
				deferFunctions = append(deferFunctions, fn)
			}
		}
		if pc == count-1 && inst.Op != Halt {
			return fmt.Errorf("program does not end with Halt")
		}
	}
	for _, fn := range deferFunctions {
		if err := p.validateDeferScopes(p.Functions[fn]); err != nil {
			return err
		}
	}
	return nil
}

