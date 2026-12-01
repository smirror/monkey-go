package object

import "testing"

func TestResultValue(t *testing.T) {
	for _, tc := range []struct {
		value   Object
		success bool
		want    string
	}{
		{&Integer{Value: 42}, true, "Ok(42)"},
		{&String{Value: "not_found"}, false, "Err(not_found)"},
		{&Option{}, true, "Ok(None)"},
	} {
		result, valid := NewResult(tc.value, tc.success)
		if !valid {
			t.Fatal("valid payload was rejected")
		}
		value, success := result.Get()
		if value != tc.value || success != tc.success {
			t.Fatalf("Get() = %v, %v", value, success)
		}
		if result.Type() != RESULT_OBJ || result.Inspect() != tc.want {
			t.Fatalf("unexpected result: %s", result.Inspect())
		}
	}
}

func TestResultRejectsInvalidPayloads(t *testing.T) {
	for _, value := range []Object{nil, &Null{}, &Error{Message: "diagnostic"}} {
		for _, success := range []bool{true, false} {
			if _, valid := NewResult(value, success); valid {
				t.Fatalf("accepted invalid payload %T", value)
			}
		}
	}
}

func TestZeroResultIsSafe(t *testing.T) {
	result := &Result{}
	if result.Inspect() != "Err(uninitialized_result)" {
		t.Fatalf("unexpected zero Result: %s", result.Inspect())
	}
	if _, ok := any(result).(Hashable); ok {
		t.Fatal("Result must not be a hash key")
	}
}
