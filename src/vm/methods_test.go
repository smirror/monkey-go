package vm

import (
	"monkey-go/src/object"
	"testing"
)

func TestLoadRootMethod(t *testing.T) {
	fn := &compiledClosure{}
	root := []object.Object{&bindingCell{value: fn}}
	m := machine{globals: root}
	if err := m.loadRootMethod(0); err != nil {
		t.Fatal(err)
	}
	if m.stack[0] != fn {
		t.Fatal("wrong closure")
	}
	m.calls = []callFrame{{slots: root}}
	m.globals = []object.Object{&object.Integer{Value: 1}}
	if err := m.loadRootMethod(0); err != nil {
		t.Fatal(err)
	}
	if m.stack[1] != fn {
		t.Fatal("wrong root closure")
	}
}

func TestLoadRootMethodRejectsInvalid(t *testing.T) {
	m := machine{globals: []object.Object{&bindingCell{}, &object.Integer{Value: 1}}}
	for _, slot := range []uint32{0, 1, 2} {
		if err := m.loadRootMethod(slot); err == nil {
			t.Fatal("invalid method accepted", slot)
		}
	}
}
