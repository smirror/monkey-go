package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestReferenceOperations(t *testing.T) {
	cell := Ref(&object.Integer{Value:1})
	if cell.Type() != object.REF_OBJ { t.Fatal("wrong reference type") }
	alias := cell
	if got := WriteRef(alias,&object.Integer{Value:42});got.Type()!=object.UNIT_OBJ { t.Fatal(got) }
	if got := ReadRef(cell).Inspect();got!="42"{t.Fatal(got)}
}

func TestReferenceOperationFailures(t *testing.T) {
	for _, result := range []object.Object{
		Ref(), Ref(&object.Null{}), ReadRef(), ReadRef(&object.Integer{}),
		ReadRef(&object.Ref{}), WriteRef(), WriteRef(&object.Integer{},&object.Unit{}),
		WriteRef(&object.Ref{},&object.Unit{}),
	}{
		if _,ok:=result.(*object.Error);!ok{t.Fatal("expected reference diagnostic")}
	}
}
