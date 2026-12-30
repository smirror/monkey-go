package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

type callFrame struct {
	pc     int
	slots  []object.Object
	stack  []object.Object
	loops  []loopFrame
	traced bool   // report this call site on failure; skip thunks and callbacks
	module uint32 // one-based module initializer, zero for an ordinary call
}

// Slots remain unboxed until captured. A declaration/iteration replaces
// the slot, while assignment updates its current cell. Escaped closures
// therefore share mutations without sharing subsequent shadow bindings.
type bindingCell struct{ value object.Object }

func (*bindingCell) Type() object.ObjectType { return "VM_BINDING_CELL" }
func (*bindingCell) Inspect() string         { return "<internal binding>" }

type compiledClosure struct {
	display         string
	signature       *types.Type
	index           uint32
	captures        []*bindingCell
	template        uint32 // 1-based; origin==nil denotes the unspecialized closure
	origin          *compiledClosure
	identity        *compiledClosure
	specializations map[uint32]*compiledClosure
}

func (c *compiledClosure) CallableSignature() *types.Type { return c.signature }
func (*compiledClosure) Type() object.ObjectType          { return object.FUNCTION_OBJ }

func (c *compiledClosure) Inspect() string {
	if c.display == "" {
		return "<compiled function>"
	}
	return c.display
}
func (c *compiledClosure) CallableIdentity() object.Object {
	if c.identity != nil {
		return c.identity
	}
	if c.origin != nil {
		return c.origin
	}
	return c
}

type deferredClosure struct{ closure *compiledClosure }

func (*deferredClosure) Type() object.ObjectType { return "VM_DEFERRED_ARGUMENT" }
func (*deferredClosure) Inspect() string         { return "<deferred argument>" }

func (m *machine) makeClosure(index uint32) *object.Error {
	if uint64(index) >= uint64(len(m.program.Functions)) {
		return invalid("function index out of bounds")
	}
	fn := m.program.Functions[index]
	if fn.Template != 0 {
		return invalid("specialized function requires template closure")
	}
	captures, err := m.captureSlots(fn.Captures)
	if err != nil {
		return err
	}
	closure := &compiledClosure{index: index, captures: captures, signature: fn.Signature, display: fn.Display}
	if fn.Thunk {
		return m.push(&deferredClosure{closure: closure})
	}
	return m.push(closure)
}

func (m *machine) captureSlots(slots []uint32) ([]*bindingCell, *object.Error) {
	captures := make([]*bindingCell, len(slots))
	for i, slot := range slots {
		if uint64(slot) >= uint64(len(m.globals)) {
			return nil, invalid("capture slot out of bounds")
		}
		value := m.globals[slot]
		if value == nil {
			return nil, invalid("uninitialized captured binding")
		}
		cell, ok := value.(*bindingCell)
		if !ok {
			cell = &bindingCell{value: value}
			m.globals[slot] = cell
		}
		captures[i] = cell
	}
	return captures, nil
}

func (m *machine) makeTemplate(index uint32) *object.Error {
	if uint64(index) >= uint64(len(m.program.Templates)) {
		return invalid("template index out of bounds")
	}
	captures, err := m.captureSlots(m.program.Templates[index].Captures)
	if err != nil {
		return err
	}
	return m.push(&compiledClosure{template: index + 1, captures: captures, signature: m.program.Templates[index].Signature, display: m.program.Templates[index].Display})
}

func (m *machine) specialize(index uint32) *object.Error {
	if uint64(index) >= uint64(len(m.program.Functions)) {
		return invalid("function index out of bounds")
	}
	fn := m.program.Functions[index]
	values, err := m.take(1)
	if err != nil {
		return err
	}
	origin, ok := values[0].(*compiledClosure)
	if !ok || fn.Template == 0 || origin.template != fn.Template || origin.origin != nil {
		return invalid("generic closure template mismatch")
	}
	if ready := origin.specializations[index]; ready != nil {
		return m.push(ready)
	}
	ready := &compiledClosure{index: index, captures: origin.captures, template: origin.template, origin: origin, identity: origin.identity, signature: fn.Signature, display: origin.display}
	if origin.specializations == nil {
		origin.specializations = make(map[uint32]*compiledClosure)
	}
	origin.specializations[index] = ready
	return m.push(ready)
}

func (m *machine) call(index uint32) *object.Error {
	if uint64(index) >= uint64(len(m.program.Functions)) {
		return invalid("function index out of bounds")
	}
	fn := m.program.Functions[index]
	if len(fn.Captures) != 0 || len(fn.ByName) != 0 || fn.Thunk || fn.Template != 0 {
		return invalid("direct call requires eager capture-free function")
	}
	args, err := m.take(fn.Arity)
	if err != nil {
		return err
	}
	return m.enterClosure(&compiledClosure{index: index}, args, true)
}

func (m *machine) callValue(arity uint32) *object.Error {
	if arity >= bytecode.MaxStack {
		return invalid("call arity exceeds stack limit")
	}
	values, err := m.take(arity + 1)
	if err != nil {
		return err
	}
	switch fn := values[0].(type) {
	case *compiledClosure:
		return m.enterClosure(fn, values[1:], true)
	case *object.Builtin:
		for _, arg := range values[1:] {
			if isDeferredArgument(arg) {
				return invalid("builtin requires eager arguments")
			}
		}
		result := fn.Fn(values[1:]...)
		clear(values)
		return m.push(result)
	default:
		return invalid("call requires a compiled function or builtin")
	}
}

func (m *machine) enterClosure(closure *compiledClosure, args []object.Object, traced bool) *object.Error {
	if len(m.calls) >= bytecode.MaxCallDepth {
		return invalid("call stack overflow")
	}
	if closure == nil || closure.template != 0 && closure.origin == nil || uint64(closure.index) >= uint64(len(m.program.Functions)) {
		return invalid("invalid function closure")
	}
	fn := m.program.Functions[closure.index]
	if uint64(len(args)) != uint64(fn.Arity) || len(closure.captures) != len(fn.Captures) {
		return invalid("function arity or capture mismatch")
	}
	for i, arg := range args {
		delayed := isDeferredArgument(arg)
		if delayed != (len(fn.ByName) != 0 && fn.ByName[i]) {
			return invalid("argument evaluation mode mismatch")
		}
	}
	// An inactive frame may hold a cleared slice from a sibling call.
	var locals []object.Object
	if i := len(m.calls); i < cap(m.calls) {
		locals = m.calls[:i+1][i].slots
	}
	if cap(locals) < int(fn.Slots) {
		locals = make([]object.Object, fn.Slots)
	} else {
		locals = locals[:fn.Slots]
	}
	// Move the common single argument without a bulk copy and clear.
	if len(args) == 1 {
		locals[0], args[0] = args[0], nil
	} else {
		copy(locals, args)
		clear(args)
	}
	for i, cell := range closure.captures {
		locals[int(fn.Arity)+i] = cell
	}
	caller := callFrame{pc: m.pc, slots: m.globals, stack: m.stack, loops: m.loops, traced: traced}
	m.calls = append(m.calls, caller)
	m.pc = int(fn.Entry)
	m.globals = locals
	// Arguments have been copied. Only the unused tail may be overwritten by the callee.
	m.stack = m.stack[len(m.stack):len(m.stack)]
	m.loops = nil
	return nil
}

// Small frames often have just one argument slot and one spare operand.
func clearSlots(slots []object.Object) {
	if len(slots) == 1 {
		slots[0] = nil
	} else {
		clear(slots)
	}
}

func (m *machine) returnFromCall() *object.Error {
	values, err := m.take(1)
	if err != nil {
		return err
	}
	value := values[0]
	if len(m.defers.scopes) != 0 {
		if failure := m.drainFrame(nil); failure != nil {
			return failure
		}
	}
	m.restoreCaller()
	return m.push(value)
}

func (m *machine) restoreCaller() {
	i := len(m.calls) - 1
	caller := m.calls[i]
	m.calls[i] = callFrame{}
	if caller.module == 0 {
		// Captures own cells. Module initializers borrow the root itself.
		clearSlots(m.globals)
		m.calls[i].slots = m.globals
		// The callee may have popped temporaries or grown a new stack.
		// Clear the original borrowed tail; push below replaces its first slot.
		if tail := caller.stack[len(caller.stack):cap(caller.stack)]; len(tail) > 1 {
			clearSlots(tail[1:])
		}
	}
	// Keep only one free buffer, even after deep recursion.
	if i+1 < cap(m.calls) {
		m.calls[:i+2][i+1].slots = nil
	}
	m.calls = m.calls[:i]
	m.pc = caller.pc
	m.globals = caller.slots
	m.stack = caller.stack
	m.loops = caller.loops
}
