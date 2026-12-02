package bytecode

import "fmt"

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

