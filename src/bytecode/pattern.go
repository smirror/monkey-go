package bytecode

import "fmt"

// PatternPlan is a bounded preorder tree, independent of the source AST.
// Tuple nodes consume Arg children; binding nodes designate frame slots.
type PatternPlan []PatternStep

type PatternKind uint8

const (
	PatternTuple PatternKind = iota + 1
	PatternBind
	PatternIgnore
	PatternUnit
	PatternRecord
)

type PatternStep struct {
	Kind PatternKind
	Arg uint32
}

func (p *Program) validatePatternOperand(index, slots uint32) error {
	if uint64(index) >= uint64(len(p.Patterns)) {
		return fmt.Errorf("pattern index out of bounds")
	}
	return p.Patterns[index].validate(slots, p.Records)
}

func (plan PatternPlan) validate(slots uint32, records []RecordPlan) error {
	if len(plan) == 0 || len(plan) > MaxStack {
		return fmt.Errorf("invalid pattern size")
	}
	pending := 1
	seen := make(map[uint32]bool)
	for _, step := range plan {
		next, err := step.advance(pending, slots, seen, records)
		if err != nil {
			return err
		}
		pending = next
	}
	if pending != 0 {
		return fmt.Errorf("incomplete pattern")
	}
	return nil
}

func (step PatternStep) validate(slots uint32, seen map[uint32]bool, records []RecordPlan) (int, error) {
	switch step.Kind {
	case PatternTuple:
		if step.Arg == 0 || step.Arg > MaxStack {
			return 0, fmt.Errorf("invalid tuple pattern arity")
		}
		return int(step.Arg), nil
	case PatternRecord:
		if uint64(step.Arg) >= uint64(len(records)) {
			return 0, fmt.Errorf("record pattern index out of bounds")
		}
		return len(records[step.Arg].Fields), nil
	case PatternBind:
		if step.Arg >= slots || seen[step.Arg] {
			return 0, fmt.Errorf("invalid or duplicate pattern binding slot")
		}
		seen[step.Arg] = true
	case PatternIgnore, PatternUnit:
		if step.Arg != 0 {
			return 0, fmt.Errorf("unexpected pattern operand")
		}
	default:
		return 0, fmt.Errorf("unknown pattern operation")
	}
	return 0, nil
}

func (step PatternStep) advance(pending int, slots uint32, seen map[uint32]bool, records []RecordPlan) (int, error) {
	if pending == 0 {
		return 0, fmt.Errorf("trailing pattern nodes")
	}
	children, err := step.validate(slots, seen, records)
	if err != nil {
		return 0, err
	}
	next := pending - 1 + children
	if next > MaxStack {
		return 0, fmt.Errorf("pattern exceeds stack limit")
	}
	return next, nil
}
