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
	pending := []object.Object{value}
	var bindings []patternBinding
	for _, step := range plan {
		last := len(pending)-1
		value := pending[last]
		pending = pending[:last]
		switch step.Kind {
		case bytecode.PatternBind:
			bindings = append(bindings, patternBinding{slot:step.Arg, value:value})
		case bytecode.PatternTuple:
			tuple, ok := value.(*object.Tuple)
			if !ok || len(tuple.Elements) != int(step.Arg) {
				return nil, invalid("tuple destructuring shape mismatch")
			}
			for i := len(tuple.Elements)-1; i >= 0; i-- {
				pending = append(pending, tuple.Elements[i])
			}
		case bytecode.PatternUnit:
			if _, ok := value.(*object.Unit); !ok {
				return nil, invalid("destructuring requires Unit")
			}
		}
	}
	return bindings, nil
}
