package bytecode

import (
	"fmt"
	"monkey-go/src/types"
)

func (p *Program) validateHeader() error {
	if p == nil || p.Version != Version {
		return fmt.Errorf("unsupported bytecode version")
	}
	return p.validateLayout()
}

func (p *Program) validateLayout() error {
	if len(p.Code) == 0 || len(p.Code)%InstructionWidth != 0 {
		return fmt.Errorf("empty or truncated bytecode")
	}
	if len(p.Spans) != len(p.Code)/InstructionWidth {
		return fmt.Errorf("invalid instruction source map")
	}
	if p.Slots > MaxSlots {
		return fmt.Errorf("global slot limit exceeded")
	}
	if len(p.TypeTargets) > MaxSlots {
		return fmt.Errorf("conversion target limit exceeded")
	}
	for _, target := range p.TypeTargets {
		if !types.ConversionTarget(target) {
			return fmt.Errorf("invalid conversion target")
		}
	}
	if len(p.Patterns) > MaxSlots {
		return fmt.Errorf("pattern table limit exceeded")
	}
	if err := p.validateRecords(); err != nil {
		return err
	}
	if len(p.RecordPaths) > MaxSlots {
		return fmt.Errorf("record path table limit exceeded")
	}
	if err := p.validateMatchTables(); err != nil {
		return err
	}
	if err := p.validateDynamicTables(); err != nil {
		return err
	}
	return p.validateConstants()
}

func (p *Program) validateConstants() error {
	for _, literal := range p.Constants {
		if _, err := literal.Value(); err != nil {
			return err
		}
	}
	return nil
}

func validateCollectionSize(inst Instruction) error {
	switch inst.Op {
	case Matrix:
		rows, cols := MatrixShape(inst.Arg)
		if !validLiteralCount(rows * cols) {
			return fmt.Errorf("invalid matrix dimensions")
		}
	case Tuple:
		if !validLiteralCount(inst.Arg) {
			return fmt.Errorf("tuple operand must be between 1 and stack limit")
		}
	case HashMap:
		if inst.Arg > MaxStack/2 {
			return fmt.Errorf("hash map operand exceeds stack limit")
		}
	}
	return nil
}

func validLiteralCount(n uint32) bool { return n != 0 && n <= MaxStack }

func (p *Program) validateTypeTarget(inst Instruction) error {
	if uint64(inst.Arg) >= uint64(len(p.TypeTargets)) {
		return fmt.Errorf("conversion target index out of bounds")
	}
	target := p.TypeTargets[inst.Arg]
	switch inst.Op {
	case ResolveGeneric:
		if target.Kind() != types.Function {
			return fmt.Errorf("expected a concrete callable signature")
		}
	case NumericParser:
		if !types.RuntimeNumeric(types.ScalarBase(target)) {
			return fmt.Errorf("parse requires a numeric target")
		}
	}
	return nil
}
