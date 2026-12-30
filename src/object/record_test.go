package object

import (
	"monkey-go/src/types"
	"testing"
)

func testRecord(t *testing.T, layout *types.Type, value Object) *Record {
	t.Helper()
	record, ok := NewRecord(layout, []Object{value})
	if !ok {
		t.Fatal("record construction failed")
	}
	return record
}

func TestRecordStorageIsImmutable(t *testing.T) {
	layout, _ := types.NewStruct("Point", []types.Field{{Name: "x", Type: types.I64}})
	values := []Object{&Integer{Value: 42}}
	a, ok := NewRecord(layout, values)
	if !ok {
		t.Fatal("invalid record")
	}
	values[0] = &Integer{Value: 0}
	if a.Type() != RECORD_OBJ {
		t.Fatal("wrong runtime tag")
	}
	if a.Inspect() != "Point {x: 42}" {
		t.Fatal(a.Inspect())
	}
	v, found := a.Get("x")
	if !found {
		t.Fatal("field missing")
	}
	if v.Inspect() != "42" {
		t.Fatal("stored field changed")
	}
	if _, ok := a.Get("y"); ok {
		t.Fatal("invented field")
	}
}

func TestRecordNominalAndStructuralEquality(t *testing.T) {
	layout, _ := types.NewStruct("Point", []types.Field{{Name: "x", Type: types.I64}})
	other, _ := types.NewStruct("Other", []types.Field{{Name: "x", Type: types.I64}})
	a := testRecord(t, layout, &Integer{Value: 42})
	for _, tc := range []struct {
		value Object
		equal bool
	}{
		{testRecord(t, layout, &Integer{Value: 42}), true},
		{testRecord(t, layout, &Integer{Value: 1}), false},
		{testRecord(t, other, &Integer{Value: 42}), false},
		{&Array{Elements: []Object{&Integer{Value: 42}}}, false},
	} {
		got, err := EqualValues(a, tc.value)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.equal {
			t.Fatal(got)
		}
	}
}

func TestRecordRejectsInvalidHostLayout(t *testing.T) {
	layout, _ := types.NewStruct("Point", []types.Field{{Name: "x", Type: types.I64}})
	for _, tc := range []struct {
		layout *types.Type
		values []Object
	}{
		{nil, nil}, {types.I64, nil}, {layout, nil}, {layout, []Object{nil}},
		{layout, []Object{&Null{}}},
	} {
		if _, ok := NewRecord(tc.layout, tc.values); ok {
			t.Fatal("invalid host record accepted")
		}
	}
}

func TestRecordWithPreservesLayoutAndStorage(t *testing.T) {
	layout, _ := types.NewStruct("Point", []types.Field{{Name: "x", Type: types.I64}, {Name: "y", Type: types.I64}})
	a, ok := NewRecord(layout, []Object{&Integer{Value: 1}, &Integer{Value: 2}})
	if !ok {
		t.Fatal("failed construction")
	}
	b, ok := a.With("x", &Integer{Value: 42})
	if !ok || b.Inspect() != "Point {x: 42, y: 2}" || a.Inspect() != "Point {x: 1, y: 2}" {
		t.Fatal("record replacement mutated the source")
	}
	if !types.Equal(a.layout, b.layout) {
		t.Fatal("nominal layout lost")
	}
	ay, _ := a.Get("y")
	by, _ := b.Get("y")
	if ay != by {
		t.Fatal("unchanged field was copied")
	}
	for _, tc := range []struct {
		name  string
		value Object
	}{
		{"missing", &Integer{}}, {"x", nil}, {"x", &Null{}}, {"x", &Error{}},
	} {
		if _, ok := a.With(tc.name, tc.value); ok {
			t.Fatal("invalid replacement accepted")
		}
	}
}
