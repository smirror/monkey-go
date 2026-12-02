package object

import "testing"

func mustRef(t *testing.T, value Object) *Ref {
	t.Helper()
	cell, ok := NewRef(value)
	if !ok {
		t.Fatal("failed construction")
	}
	return cell
}

func assertReferenceEquality(t *testing.T, left, right Object, want bool) {
	t.Helper()
	equal, err := EqualValues(left, right)
	if err != nil {
		t.Fatal(err)
	}
	if equal != want {
		t.Fatalf("reference equality = %t, want %t", equal, want)
	}
}

func TestReferenceIdentity(t *testing.T) {
	first := mustRef(t, &Integer{Value: 1})
	second := mustRef(t, &Integer{Value: 1})
	assertReferenceEquality(t, first, second, false)
	assertReferenceEquality(t, first, first, true)
}

func TestReferenceCycles(t *testing.T) {
	cell := mustRef(t, &Integer{Value: 1})
	if !cell.Write(cell) {
		t.Fatal("cycle rejected")
	}
	value, ok := cell.Read()
	if !ok {
		t.Fatal("cycle not readable")
	}
	if value != cell {
		t.Fatal("cycle not retained")
	}
	if cell.Inspect() != "Ref(<shared>)" {
		t.Fatal("invalid reference rendering")
	}
	if cell.Type() != REF_OBJ {
		t.Fatal("invalid reference type")
	}
	assertReferenceEquality(t, cell, value, true)
}

func TestReferenceRejectsInvalidConstruction(t *testing.T) {
	for _, invalid := range []Object{nil, &Null{}} {
		if _, ok := NewRef(invalid); ok {
			t.Fatal("accepted null payload")
		}
	}
}

func TestReferenceRejectsInvalidWrites(t *testing.T) {
	for _, invalid := range []Object{nil, &Null{}} {
		cell := mustRef(t, &Unit{})
		if cell.Write(invalid) {
			t.Fatal("invalid write accepted")
		}
		value, ok := cell.Read()
		if !ok {
			t.Fatal("failed write made cell unreadable")
		}
		if value.Type() != UNIT_OBJ {
			t.Fatal("failed write changed value")
		}
	}
}

func TestReferenceRejectsUninitializedCells(t *testing.T) {
	for _, cell := range []*Ref{nil, {}} {
		if _, ok := cell.Read(); ok {
			t.Fatal("uninitialized cell read")
		}
		if cell.Write(&Unit{}) {
			t.Fatal("uninitialized cell written")
		}
	}
}
