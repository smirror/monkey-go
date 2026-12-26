package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"testing"
)

func requireCallStep(t *testing.T, err *object.Error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func requireClearedSlots(t *testing.T, slots []object.Object) {
	t.Helper()
	for i, value := range slots {
		if value != nil {
			t.Fatalf("slot %d retained %T", i, value)
		}
	}
}

func TestSiblingLocalsAndModuleRoot(t *testing.T) {
	one := &object.Integer{Value: 1}
	root := []object.Object{one}
	m := machine{globals: root, program: &bytecode.Program{Functions: []bytecode.Function{{Slots: 2}}}}
	m.calls = []callFrame{{module: 1, slots: root}}
	m.stack = []object.Object{one}
	requireCallStep(t, m.returnFromCall())
	var captured []*bindingCell
	for range 3 {
		requireCallStep(t, m.enterClosure(&compiledClosure{}, nil, false))
		requireClearedSlots(t, m.globals)
		if root[0] != one {
			t.Fatal("shared module root changed")
		}
		m.globals[0] = one
		cells, err := m.captureSlots([]uint32{0})
		requireCallStep(t, err)
		captured = append(captured, cells[0])
		m.globals[1] = one
		requireCallStep(t, m.push(one))
		requireCallStep(t, m.returnFromCall())
	}
	captured[0].value = nil
	for _, cell := range captured[1:] {
		if cell.value != one {
			t.Fatal("sibling calls lost their independent captured cells")
		}
	}
	if root[0] != one {
		t.Fatal("return changed module root")
	}
}

func TestSingleArgumentReleasesStackAndLocal(t *testing.T) {
	m := machine{program: &bytecode.Program{Functions: []bytecode.Function{{Arity: 1, Slots: 1}}}}
	arg := &object.Integer{Value: 42}
	backing := []object.Object{&compiledClosure{}, arg}
	m.stack = backing
	requireCallStep(t, m.callValue(1))
	if m.globals[0] != arg {
		t.Fatal("argument not moved into local slot")
	}
	requireClearedSlots(t, backing[1:])
	locals := m.globals
	requireCallStep(t, m.push(&object.Array{}))
	requireCallStep(t, m.push(m.globals[0]))
	requireCallStep(t, m.returnFromCall())
	if len(m.stack) != 1 || m.stack[0] != arg {
		t.Fatal("wrong result after return")
	}
	requireClearedSlots(t, backing[1:])
	requireClearedSlots(t, locals)
}

func TestReturnReleasesBorrowedStack(t *testing.T) {
	t.Run("reuse", func(t *testing.T) { checkBorrowedStack(t, false) })
	t.Run("reallocate", func(t *testing.T) { checkBorrowedStack(t, true) })
}

func checkBorrowedStack(t *testing.T, grow bool) {
	caller, result := &object.Integer{Value: 1}, &object.Integer{Value: 2}
	backing := make([]object.Object, 4)
	backing[0] = caller
	m := machine{stack: backing[:1], program: &bytecode.Program{Functions: []bytecode.Function{{}}}}
	requireCallStep(t, m.enterClosure(&compiledClosure{}, nil, true))
	for range 3 {
		requireCallStep(t, m.push(&object.Array{}))
	}
	if &m.stack[0] != &backing[1] {
		t.Fatal("callee did not reuse the caller's stack")
	}
	if grow {
		requireCallStep(t, m.push(&object.Array{}))
		if &m.stack[0] == &backing[1] {
			t.Fatal("expected stack reallocation")
		}
	}
	// Popped temporaries are outside len(m.stack) by return time.
	_, err := m.take(uint32(len(m.stack)))
	requireCallStep(t, err)
	requireCallStep(t, m.push(result))
	requireCallStep(t, m.returnFromCall())
	if len(m.stack) != 2 || m.stack[0] != caller {
		t.Fatal("lost caller operand")
	}
	if m.stack[1] != result {
		t.Fatal("lost return value")
	}
	requireClearedSlots(t, backing[2:])
}

func TestReturnReleasesDeeperBuffers(t *testing.T) {
	m := machine{program: &bytecode.Program{Functions: []bytecode.Function{{Slots: 2}}}}
	one := &object.Integer{Value: 1}
	for range 8 {
		requireCallStep(t, m.enterClosure(&compiledClosure{}, nil, false))
		m.globals[1] = one
	}
	requireCallStep(t, m.push(one))
	for len(m.calls) > 0 {
		requireCallStep(t, m.returnFromCall())
	}
	free := m.calls[:cap(m.calls)]
	requireClearedSlots(t, free[0].slots)
	for _, frame := range free[1:] {
		if frame.slots != nil {
			t.Fatal("still holding a deeper frame's slots")
		}
	}
}
