package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"slices"
)

// Depth identifies the owning invocation, including calls made by callbacks
// and cleanup code. Frames without defer need no additional storage.
type deferStack struct {
	scopes   []deferScope
	calls    []deferredCall
	operands int
}

type deferScope struct {
	depth, first int
}

type deferredCall struct {
	pc     int
	values []object.Object
}

func (m *machine) deferStep(op bytecode.Opcode) *object.Error {
	d := &m.defers
	depth := len(m.calls)
	if depth == 0 || m.calls[depth-1].module != 0 {
		return invalid("defer requires a function boundary")
	}
	if op == bytecode.OpDeferEnter {
		if len(d.scopes) >= bytecode.MaxStack {
			return invalid("defer scope stack overflow")
		}
		d.scopes = append(d.scopes, deferScope{depth, len(d.calls)})
		return nil
	}
	if !m.hasDeferScope() {
		return invalid("missing defer scope")
	}
	if op == bytecode.OpDeferLeave {
		return m.leaveDeferScope(nil)
	}
	return m.registerDefer()
}

func (m *machine) registerDefer() *object.Error {
	inst, err := bytecode.Decode(m.program.Code, m.pc)
	if err != nil {
		return invalid(err.Error())
	}
	count, ok := deferredOperands(inst)
	if !ok {
		return invalid("defer requires a call instruction")
	}
	// Backward jumps must not grow a second, unbounded operand stack.
	d := &m.defers
	if len(d.calls) >= bytecode.MaxStack || d.operands+int(count) > bytecode.MaxStack*bytecode.MaxCallDepth {
		return invalid("deferred call stack overflow")
	}
	values, failure := m.take(count)
	if failure != nil {
		return failure
	}
	call := deferredCall{m.pc, slices.Clone(values)}
	if failure := m.push(&object.Unit{}); failure != nil {
		return failure
	}
	d.calls = append(d.calls, call)
	d.operands += len(values)
	m.pc++
	return nil
}

func deferredOperands(inst bytecode.Instruction) (uint32, bool) {
	switch inst.Op {
	case bytecode.CallValue:
		return inst.Arg + 1, true
	case bytecode.Print:
		return inst.Arg, true
	case bytecode.CollectionMember:
		spec, ok := bytecode.CollectionMemberSpec(inst.Arg)
		return spec.Arity, ok
	default:
		return 0, false
	}
}

func (m *machine) hasDeferScope() bool {
	scopes := m.defers.scopes
	return len(scopes) != 0 && scopes[len(scopes)-1].depth == len(m.calls)
}

func (m *machine) drainFrame(failure *object.Error) *object.Error {
	for m.hasDeferScope() {
		failure = m.leaveDeferScope(failure)
	}
	return failure
}

func (m *machine) leaveDeferScope(failure *object.Error) *object.Error {
	d := &m.defers
	i := len(d.scopes) - 1
	first := d.scopes[i].first
	d.scopes = d.scopes[:i]
	for len(d.calls) > first {
		// Pop before re-entry: a cleanup can register and fail in turn.
		j := len(d.calls) - 1
		call := d.calls[j]
		d.calls[j] = deferredCall{}
		d.calls = d.calls[:j]
		d.operands -= len(call.values)
		if m.cleanup != nil {
			m.cleanup(m.program.Spans[call.pc], failure != nil)
		}
		failure = object.CombineDeferredErrors(failure, m.invokeDeferred(call))
	}
	return failure
}

func (m *machine) runDeferred(depth int) *object.Error {
	for {
		if failure := m.callbackStep(); failure != nil {
			return m.unwind(failure, depth)
		}
		if len(m.calls) <= depth {
			break
		}
	}
	if len(m.stack) != 1 {
		return invalid("unbalanced deferred call")
	}
	if _, ok := m.stack[0].(*object.Unit); !ok {
		return &object.Error{Kind: diagnostic.Runtime, Message: "deferred call must return Unit"}
	}
	return nil
}

// Execute the original call at its own source location with an isolated
// operand stack. Keep the real machine, call depth, session and captures.
func (m *machine) invokeDeferred(call deferredCall) *object.Error {
	depth := len(m.calls)
	pc, stack := m.pc, m.stack
	m.pc, m.stack = call.pc, call.values
	failure := m.runDeferred(depth)
	m.pc, m.stack = pc, stack
	if failure != nil {
		return located(failure, m.program.Spans[call.pc])
	}
	return nil
}
