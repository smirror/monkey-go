package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
)

type loopFrame struct {
	id       uint32
	depth    int
	iterator object.Iterator
}

func (m *machine) enterLoop(id uint32, iterator object.Iterator) *object.Error {
	if len(m.loops) >= bytecode.MaxSlots {
		return invalid("loop stack overflow")
	}
	for _, loop := range m.loops {
		if loop.id == id {
			return invalid("duplicate active loop marker")
		}
	}
	m.loops = append(m.loops, loopFrame{id: id, depth: len(m.stack), iterator: iterator})
	return nil
}

func (m *machine) enterFor(id uint32) *object.Error {
	values, failure := m.take(1)
	if failure != nil {
		return failure
	}
	iterable, ok := values[0].(object.Iterable)
	if !ok {
		return invalid("for-in requires an iterable")
	}
	return m.enterLoop(id, iterable.Iterator())
}

func (m *machine) nextFor(slot uint32) *object.Error {
	if len(m.loops) == 0 || m.loops[len(m.loops)-1].iterator == nil {
		return invalid("no active for iterator")
	}
	if uint64(slot) >= uint64(len(m.globals)) {
		return invalid("iteration slot out of bounds")
	}
	value, more := m.loops[len(m.loops)-1].iterator.Next()
	if more {
		if failure, ok := value.(*object.Error); ok {
			return failure
		}
		if value == nil {
			return invalid("iterator produced nil")
		}
		m.globals[slot] = value
	}
	// The compiler consumes this flag immediately. Other bytecode may
	// observe the Bool itself. Preserve the normal push and overflow then.
	if len(m.stack) < bytecode.MaxStack {
		if next, err := bytecode.Decode(m.program.Code, m.pc); err == nil && next.Op == bytecode.JumpFalse {
			m.pc++
			if !more {
				m.pc = int(next.Arg)
			}
			return nil
		}
	}
	return m.push(&object.Boolean{Value: more})
}

func (m *machine) resetLoop(id uint32, leave bool) *object.Error {
	for i := len(m.loops) - 1; i >= 0; i-- {
		frame := m.loops[i]
		if frame.id != id {
			continue
		}
		if leave && i != len(m.loops)-1 {
			return invalid("cannot leave a non-innermost loop")
		}
		if frame.depth > len(m.stack) {
			return invalid("stack below loop marker")
		}
		clear(m.stack[frame.depth:])
		m.stack = m.stack[:frame.depth]
		end := i + 1
		if leave {
			end = i
		}
		clear(m.loops[end:])
		m.loops = m.loops[:end]
		return nil
	}
	return invalid("inactive loop marker")
}
