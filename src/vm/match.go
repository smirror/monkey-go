package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
)

func (m *machine) matchOperation(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.EnumNew:
		return m.newEnum(inst.Arg)
	case bytecode.MatchPattern:
		return m.matchPattern(inst.Arg)
	case bytecode.Propagate:
		return m.propagate()
	case bytecode.MatchFail:
		return invalid("non-exhaustive match")
	default:
		return invalid("unsupported instruction")
	}
}

func (m *machine) newEnum(index uint32) *object.Error {
	plan := m.program.Enums[index]
	count, err := plan.Arity()
	if err != nil {
		return invalid(err.Error())
	}
	values, failure := m.take(uint32(count))
	if failure != nil {
		return failure
	}
	value, ok := object.NewEnum(plan.Layout, plan.Variant, values)
	if !ok {
		return invalid("invalid checked enum payload")
	}
	return m.push(value)
}

func (m *machine) matchPattern(index uint32) *object.Error {
	plan := m.program.Matches[index]
	values, failure := m.take(1 + plan.Literals)
	if failure != nil {
		return failure
	}
	state := matchExecution{patternMatch: patternMatch{pending: []object.Object{values[0]}, records: m.program.Records}, enums: m.program.Enums, literals: values[1:]}
	matched, failure := state.test(plan.Steps)
	if failure != nil {
		return failure
	}
	if matched {
		for _, binding := range state.bindings {
			m.globals[binding.slot] = binding.value
		}
	}
	return m.push(&object.Boolean{Value: matched})
}

type matchExecution struct {
	patternMatch
	enums    []bytecode.EnumPlan
	literals []object.Object
}

func (s *matchExecution) test(plan bytecode.PatternPlan) (bool, *object.Error) {
	for _, step := range plan {
		matched, failure := s.matchStep(step)
		if !matched || failure != nil {
			return matched, failure
		}
	}
	return true, nil
}

func (s *matchExecution) matchStep(step bytecode.PatternStep) (bool, *object.Error) {
	last := len(s.pending) - 1
	value := s.pending[last]
	switch step.Kind {
	case bytecode.PatternEnum, bytecode.PatternLiteral, bytecode.PatternNone, bytecode.PatternSome, bytecode.PatternOk, bytecode.PatternErr:
		s.pending = s.pending[:last]
		return s.refutable(step, value)
	default:
		// The shared irrefutable matcher reports shape mismatches as
		// bytecode failures. For a refutable arm those are normal misses.
		return s.step(step) == nil, nil
	}
}

func (s *matchExecution) refutable(step bytecode.PatternStep, value object.Object) (bool, *object.Error) {
	switch step.Kind {
	case bytecode.PatternEnum:
		return s.enum(value, s.enums[step.Arg]), nil
	case bytecode.PatternLiteral:
		equal, err := object.EqualValues(value, s.literals[step.Arg])
		if err != nil {
			return false, invalid(err.Error())
		}
		return equal, nil
	case bytecode.PatternNone, bytecode.PatternSome:
		return s.option(value, step.Kind == bytecode.PatternSome), nil
	default:
		return s.result(value, step.Kind == bytecode.PatternOk), nil
	}
}

func (s *matchExecution) enum(value object.Object, plan bytecode.EnumPlan) bool {
	enum, ok := value.(*object.Enum)
	if !ok {
		return false
	}
	payload, ok := enum.Match(plan.Layout, plan.Variant)
	if !ok {
		return false
	}
	for i := len(payload) - 1; i >= 0; i-- {
		s.pending = append(s.pending, payload[i])
	}
	return true
}

func (s *matchExecution) option(value object.Object, some bool) bool {
	option, ok := value.(*object.Option)
	if !ok {
		return false
	}
	payload, present := option.Get()
	if present != some {
		return false
	}
	if present {
		s.pending = append(s.pending, payload)
	}
	return true
}

func (s *matchExecution) result(value object.Object, success bool) bool {
	result, ok := value.(*object.Result)
	if !ok {
		return false
	}
	payload, ok := result.Get()
	if ok != success {
		return false
	}
	s.pending = append(s.pending, payload)
	return true
}

func (m *machine) propagate() *object.Error {
	if len(m.calls) == 0 {
		return invalid("propagation requires a function boundary")
	}
	if len(m.stack) == 0 {
		return invalid("stack underflow: propagation requires a value")
	}
	i := len(m.stack) - 1
	result := evaluator.ApplyPropagation(m.stack[i])
	switch tagged := result.(type) {
	case *object.ReturnValue:
		// The original tag is still on top. Return drops intermediate
		// operands and loop markers in the current function only.
		return m.returnFromCall()
	case *object.Error:
		return tagged
	default:
		m.stack[i] = result
		return nil
	}
}
