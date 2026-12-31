package types

import "testing"

func makePoint(t *testing.T) *Type {
	t.Helper()
	typ, err := NewStruct("Point", []Field{{Name: "x", Type: I64}})
	if err != nil {
		t.Fatal(err)
	}
	return typ
}

func TestNominalStructIdentity(t *testing.T) {
	first, second := makePoint(t), makePoint(t)
	if Equal(first, second) {
		t.Fatal("distinct declarations share identity")
	}
	if Assignable(first, second) {
		t.Fatal("distinct declarations are interchangeable")
	}
	var solver Solver
	if err := solver.Unify(first, second); err == nil {
		t.Fatal("nominal types unified")
	}
	if !Equal(solver.Resolve(first), first) {
		t.Fatal("solver changed identity")
	}
}

func TestImmutableStructLayout(t *testing.T) {
	fields := []Field{{Name: "x", Type: I64}}
	first, err := NewStruct("Point", fields)
	if err != nil {
		t.Fatal(err)
	}
	fields[0].Type = Text
	clone := first.Fields()
	clone[0].Name = "bad"
	index, typ, ok := first.FieldIndex("x")
	if !ok {
		t.Fatal("field was lost")
	}
	if index != 0 {
		t.Fatal("field position changed")
	}
	if !Equal(typ, I64) {
		t.Fatal("field type changed")
	}
	if first.StructName() != "Point" {
		t.Fatal("name changed")
	}
	if !Concrete(first) {
		t.Fatal("struct is not concrete")
	}
}

func TestStructDescriptorValidation(t *testing.T) {
	if _, err := NewStruct("", nil); err == nil {
		t.Fatal("missing name accepted")
	}
	wide, _ := Numeric(Float, 16, false)
	for _, fields := range [][]Field{
		{{Name: "", Type: I64}},
		{{Name: "x", Type: nil}},
		{{Name: "x", Type: FreshVariable()}},
		{{Name: "x", Type: wide}},
		{{Name: "x", Type: I64}, {Name: "x", Type: Bool}},
	} {
		if _, err := NewStruct("Bad", fields); err == nil {
			t.Fatal("invalid layout accepted")
		}
	}
}

func TestFieldLookupOnEmptyAndScalarTypes(t *testing.T) {
	empty, err := NewStruct("Empty", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := empty.FieldIndex("missing"); ok {
		t.Fatal("invented field")
	}
	if _, _, ok := I64.FieldIndex("x"); ok {
		t.Fatal("scalar has fields")
	}
	if I64.StructName() != "" {
		t.Fatal("scalar has nominal name")
	}
	if I64.Fields() != nil {
		t.Fatal("scalar has nominal layout")
	}
}

func TestModulePathNeedsNamespaceIdentity(t *testing.T) {
	layout, err := NewModuleNamespace("nested/名.mk", nil)
	if err != nil || layout.ModulePath() != "nested/名.mk" {
		t.Fatal(layout, err)
	}
	ordinary, err := NewStruct(layout.StructName(), nil)
	if err != nil || ordinary.ModulePath() != "" {
		t.Fatal(ordinary, err)
	}
}
