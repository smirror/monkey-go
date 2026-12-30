package object

import (
	"math"
	"testing"
)

func TestMatrixStorageShapeAndCopy(t *testing.T) {
	input := []Object{&Integer{Value: 1}, &Integer{Value: 2}, &Integer{Value: 3}, &Integer{Value: 4}}
	m, ok := NewMatrix(2, 2, input)
	if !ok || m.Type() != MATRIX_OBJ || m.Inspect() != "[1, 2; 3, 4]" {
		t.Fatal("construction failed")
	}
	input[0] = &Integer{Value: 99}
	rows, columns := m.Shape()
	if rows != 2 || columns != 2 {
		t.Fatal("shape lost")
	}
	for _, tc := range []struct {
		r, c int64
		want string
	}{{0, 0, "1"}, {-1, -1, "4"}, {1, 0, "3"}} {
		value, present := m.At(tc.r, tc.c)
		if !present || value.Inspect() != tc.want {
			t.Fatal("incorrect coordinate", tc)
		}
	}
	for _, index := range []int64{-3, 2, math.MinInt64, math.MaxInt64} {
		if _, ok := m.At(index, 0); ok {
			t.Fatal("out-of-range row accepted", index)
		}
		if _, ok := m.At(0, index); ok {
			t.Fatal("out-of-range column accepted", index)
		}
	}
	next, ok := m.With(0, -1, &Integer{Value: 42})
	if !ok || next.Inspect() != "[1, 42; 3, 4]" || m.Inspect() != "[1, 2; 3, 4]" {
		t.Fatal("update mutated original")
	}
	array := m.ToArray()
	array.Elements[0].(*Array).Elements[0] = &Integer{Value: 99}
	if m.Inspect() != "[1, 2; 3, 4]" {
		t.Fatal("conversion leaked storage")
	}
	if _, ok := m.With(3, 0, &Integer{}); ok {
		t.Fatal("invalid update accepted")
	}
	if _, ok := m.With(0, 0, nil); ok {
		t.Fatal("nil update accepted")
	}
}

func TestMatrixValidationAndEquality(t *testing.T) {
	for _, tc := range []struct {
		rows, columns int
		values        []Object
	}{
		{-1, 0, nil}, {1, -1, nil}, {2, 2, []Object{&Integer{}}},
		{1, 1, []Object{nil}}, {1, 1, []Object{&Null{}}},
		{math.MaxInt, math.MaxInt, []Object{&Integer{}}},
	} {
		if _, ok := NewMatrix(tc.rows, tc.columns, tc.values); ok {
			t.Fatal("invalid matrix accepted", tc.rows, tc.columns)
		}
	}
	values := []Object{&Integer{Value: 1}, &Integer{Value: 2}}
	m, _ := NewMatrix(1, 2, values)
	same, _ := NewMatrix(1, 2, values)
	other, _ := NewMatrix(2, 1, values)
	if m.Inspect() != "[1, 2;]" {
		t.Fatal(m.Inspect())
	}
	for _, tc := range []struct {
		other Object
		want  bool
	}{{same, true}, {other, false}, {m.ToArray(), false}} {
		got, err := EqualValues(m, tc.other)
		if err != nil || got != tc.want {
			t.Fatalf("matrix equality = %v, %v", got, err)
		}
	}
}
