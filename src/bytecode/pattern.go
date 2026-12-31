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
	PatternEnum
	PatternLiteral
	PatternNone
	PatternSome
	PatternOk
	PatternErr
)

type PatternStep struct {
	Kind PatternKind
	Arg  uint32
}

func (p *Program) validatePatternOperand(index, slots uint32) error {
	if uint64(index) >= uint64(len(p.Patterns)) {
		return fmt.Errorf("pattern index out of bounds")
	}
	return p.Patterns[index].validate(slots, p.Records)
}

func (plan PatternPlan) validate(slots uint32, records []RecordPlan) error {
	seen := make(map[uint32]bool)
	return plan.validateTree(func(step PatternStep) (int, error) {
		return step.childCount(slots, seen, records)
	})
}

func (plan PatternPlan) validateTree(children func(PatternStep) (int, error)) error {
	if len(plan) == 0 || len(plan) > MaxStack {
		return fmt.Errorf("invalid pattern size")
	}
	pending := 1
	for _, step := range plan {
		next, err := step.advance(pending, children)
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

func (step PatternStep) childCount(slots uint32, seen map[uint32]bool, records []RecordPlan) (int, error) {
	switch step.Kind {
	case PatternTuple:
		return step.tupleArity()
	case PatternRecord:
		if uint64(step.Arg) >= uint64(len(records)) {
			return 0, fmt.Errorf("record pattern index out of bounds")
		}
		if records[step.Arg].Layout.IsModuleNamespace() {
			return 0, fmt.Errorf("module namespace cannot be a record pattern")
		}
		return len(records[step.Arg].Fields), nil
	case PatternBind:
		return 0, step.validateBinding(slots, seen)
	case PatternIgnore, PatternUnit:
		return 0, step.validateLeaf()
	default:
		return 0, fmt.Errorf("unknown pattern operation")
	}
}

func (step PatternStep) tupleArity() (int, error) {
	if step.Arg == 0 || step.Arg > MaxStack {
		return 0, fmt.Errorf("invalid tuple pattern arity")
	}
	return int(step.Arg), nil
}

func (step PatternStep) validateBinding(slots uint32, seen map[uint32]bool) error {
	if step.Arg >= slots || seen[step.Arg] {
		return fmt.Errorf("invalid or duplicate pattern binding slot")
	}
	seen[step.Arg] = true
	return nil
}

func (step PatternStep) validateLeaf() error {
	if step.Arg != 0 {
		return fmt.Errorf("unexpected pattern operand")
	}
	return nil
}

func (step PatternStep) advance(pending int, count func(PatternStep) (int, error)) (int, error) {
	if pending == 0 {
		return 0, fmt.Errorf("trailing pattern nodes")
	}
	children, err := count(step)
	if err != nil {
		return 0, err
	}
	next := pending - 1 + children
	if next > MaxStack {
		return 0, fmt.Errorf("pattern exceeds stack limit")
	}
	return next, nil
}
