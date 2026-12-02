package bytecode

import (
	"fmt"
	"math"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

const MaxSlots = 4096
const MaxStack = 4096

// Literal stores only supported immutable scalar values, not arbitrary Go
// objects. The instruction stream and pool are currently an in-memory API.
type Literal struct {
	Kind types.Kind
	Integer int64
	Float float64
	Bool bool
	Text string
}

func (l Literal) Value() (object.Object, error) {
	switch l.Kind {
	case types.Integer:
		return &object.Integer{Value: l.Integer}, nil
	case types.Float:
		if math.IsNaN(l.Float) || math.IsInf(l.Float, 0) {
			return nil, fmt.Errorf("non-finite float constant")
		}
		return &object.Float{Value: l.Float}, nil
	case types.Boolean:
		return &object.Boolean{Value: l.Bool}, nil
	case types.String:
		return &object.String{Value: l.Text}, nil
	case types.Unit:
		return &object.Unit{}, nil
	default:
		return nil, fmt.Errorf("unsupported constant kind %d", l.Kind)
	}
}

type Program struct {
	Version uint16
	Code []byte
	Constants []Literal
	Spans []token.Span
	Slots uint32
}

func (p *Program) Validate() error {
	if err := p.validateHeader(); err != nil {
		return err
	}
	count := len(p.Code)/InstructionWidth
	for pc := 0; pc < count; pc++ {
		inst, err := Decode(p.Code, pc)
		if err != nil {
			return err
		}
		if err := p.validateOperand(inst, pc, count); err != nil {
			return err
		}
		if pc == count-1 && inst.Op != Halt {
			return fmt.Errorf("program does not end with Halt")
		}
	}
	return nil
}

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

func (p *Program) validateOperand(inst Instruction, pc, count int) error {
	switch inst.Op {
	case Constant:
		if uint64(inst.Arg) >= uint64(len(p.Constants)) {
			return fmt.Errorf("constant index out of bounds")
		}
	case Load, Store:
		if inst.Arg >= p.Slots {
			return fmt.Errorf("global slot out of bounds")
		}
	case Jump, JumpFalse, JumpTrue:
		return validateForwardJump(inst.Arg, pc, count)
	case Array:
		if inst.Arg > MaxStack {
			return fmt.Errorf("array operand exceeds stack limit")
		}
	}
	return nil
}

// Version 1 is an acyclic expression/branch subset.
func validateForwardJump(target uint32, pc, count int) error {
	if uint64(target) <= uint64(pc) || uint64(target) >= uint64(count) {
		return fmt.Errorf("invalid forward jump target")
	}
	return nil
}
