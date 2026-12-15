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
