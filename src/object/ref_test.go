package object

import "testing"

func TestReferenceIdentityAndCycles(t *testing.T) {
	first, ok := NewRef(&Integer{Value:1})
	if !ok { t.Fatal("failed construction") }
	second, _ := NewRef(&Integer{Value:1})
	equal, err := EqualValues(first, second)
	if err != nil || equal { t.Fatal("separate cells compare equal") }
	if !first.Write(first) { t.Fatal("cycle rejected") }
	value, ok := first.Read()
	if !ok || value != first { t.Fatal("cycle not retained") }
	if first.Inspect() != "Ref(<shared>)" || first.Type() != REF_OBJ {
		t.Fatal("invalid reference rendering")
	}
	equal, err = EqualValues(first, value)
	if err != nil || !equal { t.Fatal("identity comparison failed") }
}

func TestReferenceRejectsInvalidHostValues(t *testing.T) {
	for _, invalid := range []Object{nil, &Null{}} {
		if _, ok := NewRef(invalid); ok { t.Fatal("accepted null payload") }
		cell, _ := NewRef(&Unit{})
		if cell.Write(invalid) { t.Fatal("invalid write accepted") }
		if value, ok := cell.Read(); !ok || value.Type() != UNIT_OBJ {
			t.Fatal("failed write changed value")
		}
	}
	for _, cell := range []*Ref{nil, {}} {
		if _, ok := cell.Read(); ok { t.Fatal("uninitialized cell read") }
		if cell.Write(&Unit{}) { t.Fatal("uninitialized cell written") }
	}
}
