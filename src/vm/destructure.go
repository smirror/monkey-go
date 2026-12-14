package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
)

type patternBinding struct {
	slot uint32
	value object.Object
}

func (m *machine) destructure(index uint32) *object.Error {
	if len(m.stack) == 0 {
		return invalid("stack underflow: destructuring requires a value")
	}
	// Program.Validate checks the plan and every frame-relative binding slot.
	plan := m.program.Patterns[index]
	bindings, failure := collectPatternBindings(plan, m.stack[len(m.stack)-1])
	if failure != nil {
		return failure
	}
	for _, binding := range bindings {
		// Replace rather than update old capture cells, exactly like Bind.
		m.globals[binding.slot] = binding.value
	}
	return nil
}

func collectPatternBindings(plan bytecode.PatternPlan, value object.Object) ([]patternBinding, *object.Error) {
	state := patternMatch{pending: []object.Object{value}}
	for _, step := range plan {
		if failure := state.step(step); failure != nil {
			return nil, failure
		}
	}
	return state.bindings, nil
}

type patternMatch struct {
	pending []object.Object
	bindings []patternBinding
}

func (s *patternMatch) step(step bytecode.PatternStep) *object.Error {
	last := len(s.pending)-1
	value := s.pending[last]
	s.pending = s.pending[:last]
	switch step.Kind {
	case bytecode.PatternBind:
		s.bindings = append(s.bindings, patternBinding{slot:step.Arg, value:value})
	case bytecode.PatternTuple:
		return s.tuple(value, step.Arg)
	case bytecode.PatternUnit:
		if _, ok := value.(*object.Unit); !ok {
			return invalid("destructuring requires Unit")
		}
	}
	return nil
}

func (s *patternMatch) tuple(value object.Object, arity uint32) *object.Error {
	tuple, ok := value.(*object.Tuple)
	if !ok || len(tuple.Elements) != int(arity) {
		return invalid("tuple destructuring shape mismatch")
	}
	for i := len(tuple.Elements)-1; i >= 0; i-- {
		s.pending = append(s.pending, tuple.Elements[i])
	}
	return nil
}
