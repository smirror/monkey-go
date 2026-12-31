package vm

import (
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
)

// Callback inputs already have values, even when a source parameter is lazy.
type evaluatedArgument struct{ value object.Object }

func (*evaluatedArgument) Type() object.ObjectType { return "VM_EVALUATED_ARGUMENT" }
func (*evaluatedArgument) Inspect() string         { return "<evaluated argument>" }

func isDeferredArgument(value object.Object) bool {
	switch value.(type) {
	case *deferredClosure, *evaluatedArgument:
		return true
	default:
		return false
	}
}

func (m *machine) resolveCallback(value object.Object, arity int) (builtin.Callback, *object.Error) {
	switch fn := value.(type) {
	case *compiledClosure:
		if !m.validCallbackClosure(fn) {
			return nil, invalid("invalid callback closure")
		}
		if int(m.program.Functions[fn.index].Arity) != arity {
			return nil, invalid("invalid callback arity")
		}
		return func(args ...object.Object) object.Object { return m.invokeCallback(fn, args) }, nil
	case *object.Builtin:
		return builtin.Callback(fn.Fn), nil
	default:
		return nil, invalid("callback must be a function")
	}
}

func (m *machine) invokeCallback(fn *compiledClosure, args []object.Object) object.Object {
	depth := len(m.calls)
	modes := m.program.Functions[fn.index].ByName
	for i := range modes {
		if modes[i] {
			args[i] = &evaluatedArgument{value: args[i]}
		}
	}
	if failure := m.enterClosure(fn, args, false); failure != nil {
		return failure
	}
	for len(m.calls) > depth {
		if failure := m.callbackStep(); failure != nil {
			return failure
		}
	}
	values, failure := m.take(1)
	if failure != nil {
		return failure
	}
	return values[0]
}

// Re-enter the same machine, including the existing depth limit, captured
// cells, source spans and active caller. On failure the outer run reports
// the still-present call frames exactly once.
func (m *machine) callbackStep() *object.Error {
	pc := m.pc
	inst, err := bytecode.Decode(m.program.Code, pc)
	if err != nil {
		return invalid(err.Error())
	}
	span := m.program.Spans[pc]
	switch inst.Op {
	case bytecode.Halt:
		return invalid("Halt inside callback")
	case bytecode.Return:
		if failure := m.returnFromCall(); failure != nil {
			return located(failure, span)
		}
	default:
		m.pc++
		if failure := m.step(inst, span); failure != nil {
			return located(failure, span)
		}
	}
	return nil
}

func (m *machine) validCallbackClosure(fn *compiledClosure) bool {
	if fn.template != 0 && fn.origin == nil {
		return false
	}
	return uint64(fn.index) < uint64(len(m.program.Functions))
}
