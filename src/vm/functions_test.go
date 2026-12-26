package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"testing"
)

func TestSiblingLocalsAndModuleRoot(t *testing.T) {
	one := &object.Integer{Value: 1}
	root := []object.Object{one}
	m := machine{globals: root, program: &bytecode.Program{Functions: []bytecode.Function{{Slots: 2}}}}
	m.calls = []callFrame{{module: 1, slots: root}}
	m.stack = []object.Object{one}
	if err := m.returnFromCall(); err != nil {
		t.Fatal(err)
	}
	var captured []*bindingCell
	for range 3 {
		if err := m.enterClosure(&compiledClosure{}, nil, false); err != nil {
			t.Fatal(err)
		}
		if m.globals[0] != nil || m.globals[1] != nil || root[0] != one {
			t.Fatal("uninitialized slot or shared module root changed")
		}
		m.globals[0] = one
		cells, err := m.captureSlots([]uint32{0})
		if err != nil {
			t.Fatal(err)
		}
		captured = append(captured, cells[0])
		m.globals[1] = one
		if err := m.push(one); err != nil {
			t.Fatal(err)
		}
		if err := m.returnFromCall(); err != nil {
			t.Fatal(err)
		}
	}
	captured[0].value = nil
	if captured[1].value != one || captured[2].value != one || root[0] != one {
		t.Fatal("sibling calls lost their independent captured cells")
	}
}

func TestSingleArgumentReleasesStackAndLocal(t *testing.T) {
	m := machine{program: &bytecode.Program{Functions: []bytecode.Function{{Arity: 1, Slots: 1}}}}
	fn := &compiledClosure{}
	arg := &object.Integer{Value: 42}
	backing := []object.Object{fn, arg}
	m.stack = backing
	if err := m.callValue(1); err != nil {
		t.Fatal(err)
	}
	if m.globals[0] != arg || backing[1] != nil {
		t.Fatal("argument not moved into local slot")
	}
	locals := m.globals
	if err := m.push(&object.Array{}); err != nil {
		t.Fatal(err)
	}
	if err := m.push(m.globals[0]); err != nil {
		t.Fatal(err)
	}
	if err := m.returnFromCall(); err != nil {
		t.Fatal(err)
	}
	if len(m.stack) != 1 || m.stack[0] != arg || backing[1] != nil || locals[0] != nil {
		t.Fatal("wrong result or retained operand/local after return")
	}
}

func TestReturnReleasesBorrowedStack(t *testing.T) {
	for _, tc := range []struct {
		name string
		grow bool
	}{{"reuse", false}, {"reallocate", true}} {
		t.Run(tc.name, func(t *testing.T) {
			caller, result := &object.Integer{Value: 1}, &object.Integer{Value: 2}
			backing := make([]object.Object, 4)
			backing[0] = caller
			m := machine{stack: backing[:1], program: &bytecode.Program{Functions: []bytecode.Function{{}}}}
			if err := m.enterClosure(&compiledClosure{}, nil, true); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				if err := m.push(&object.Array{}); err != nil {
					t.Fatal(err)
				}
			}
			if &m.stack[0] != &backing[1] {
				t.Fatal("callee did not reuse the caller's stack")
			}
			if tc.grow {
				if err := m.push(&object.Array{}); err != nil {
					t.Fatal(err)
				}
				if &m.stack[0] == &backing[1] {
					t.Fatal("expected stack reallocation")
				}
			}
			// Popped temporaries are outside len(m.stack) by return time.
			if _, err := m.take(uint32(len(m.stack))); err != nil {
				t.Fatal(err)
			}
			if err := m.push(result); err != nil {
				t.Fatal(err)
			}
			if err := m.returnFromCall(); err != nil {
				t.Fatal(err)
			}
			if len(m.stack) != 2 || m.stack[0] != caller || m.stack[1] != result {
				t.Fatal("lost caller operand or return value")
			}
			if backing[2] != nil || backing[3] != nil {
				t.Fatal("caller stack retained popped temporaries")
			}
		})
	}
}

func TestReturnReleasesDeeperBuffers(t *testing.T) {
	m := machine{program: &bytecode.Program{Functions: []bytecode.Function{{Slots: 2}}}}
	one := &object.Integer{Value: 1}
	for range 8 {
		if err := m.enterClosure(&compiledClosure{}, nil, false); err != nil {
			t.Fatal(err)
		}
		m.globals[1] = one
	}
	if err := m.push(one); err != nil {
		t.Fatal(err)
	}
	for len(m.calls) > 0 {
		if err := m.returnFromCall(); err != nil {
			t.Fatal(err)
		}
	}
	free := m.calls[:cap(m.calls)]
	for i, frame := range free {
		if i > 0 && frame.slots != nil {
			t.Fatal("still holding a deeper frame's slots")
		}
		for _, value := range frame.slots {
			if value != nil {
				t.Fatal("finished frame retained a value")
			}
		}
	}
}
