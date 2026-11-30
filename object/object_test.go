package object

import (
	"math"
	"testing"
)

func TestStringHashKey(t *testing.T) {
	hello1 := &String{Value: "Hello World"}
	hello2 := &String{Value: "Hello World"}
	diff1 := &String{Value: "My name is johnny"}
	diff2 := &String{Value: "My name is johnny"}

	if hello1.HashKey() != hello2.HashKey() {
		t.Errorf("strings with same content have different hash keys")
	}

	if diff1.HashKey() != diff2.HashKey() {
		t.Errorf("strings with same content have different hash keys")
	}

	if hello1.HashKey() == diff1.HashKey() {
		t.Errorf("strings with different content have same hash keys")
	}
}

func TestFloatObject(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{0, "0.0"},
		{math.Copysign(0, -1), "-0.0"},
		{1, "1.0"},
		{-1.25, "-1.25"},
		{1e20, "1e+20"},
		{math.SmallestNonzeroFloat64, "5e-324"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "+Inf"},
		{math.Inf(-1), "-Inf"},
	} {
		value := &Float{Value: tc.value}
		if got := value.Type(); got != FLOAT_OBJ {
			t.Fatalf("type = %s", got)
		}
		if got := value.Inspect(); got != tc.want {
			t.Fatalf("inspect(%g) = %q, want %q", tc.value, got, tc.want)
		}
		if _, ok := any(value).(Hashable); ok {
			t.Fatal("Float must not be hashable")
		}
	}
}
