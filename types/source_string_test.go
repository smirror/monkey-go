package types

import "testing"

func TestSourceStringPreservesInternalID(t *testing.T) {
	option, _ := Apply(Option, I64)
	array, _ := Apply(Array, option)
	if got := SourceString(array); got != "Array[Option[i64]]" {
		t.Fatal(got)
	}
	if got := array.ID(); got != "Array<Option<i64>>" {
		t.Fatal(got)
	}
	call, _ := Callable([]Parameter{{Type: I64, ByName: true}}, Bool)
	union, _ := Join(call, NoneType)
	if got := SourceString(union); got != "None | (fn(lazy i64) -> Bool)" {
		t.Fatal(got)
	}
}
