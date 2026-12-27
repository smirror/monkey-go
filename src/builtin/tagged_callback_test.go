package builtin

import (
	"testing"

	"monkey-go/src/object"
)

func TestTaggedCallbackBranches(t *testing.T) {
	n := intIndex(1)
	run := resolveTestCallback
	wrap := testCallback(func(a ...object.Object) object.Object { return Some(a[0]) })
	fallback := testCallback(func(a ...object.Object) object.Object {
		if len(a) != 0 {
			t.Fatal("unexpected None payload")
		}
		return Some(n)
	})
	assertValue(t, AndThen(run, Some(n), wrap), object.OPTION_OBJ, "Some(1)")
	assertValue(t, OrElse(run, None(), fallback), object.OPTION_OBJ, "Some(1)")
	assertValue(t, Map(run, Some(n), wrap), object.OPTION_OBJ, "Some(Some(1))")
	assertValue(t, Map(run, Ok(n), wrap), object.RESULT_OBJ, "Ok(Some(1))")
	assertValue(t, MapErr(run, Err(n), wrap), object.RESULT_OBJ, "Err(Some(1))")
	skip := testCallback(func(...object.Object) object.Object { t.Fatal("inactive callback ran"); return nil })
	absent, present, failed, success := None(), Some(n), Err(n), Ok(n)
	if AndThen(run, absent, skip) != absent || OrElse(run, present, skip) != present {
		t.Fatal("inactive chain changed value")
	}
	if Map(run, absent, skip) != absent || Map(run, failed, skip) != failed {
		t.Fatal("inactive map changed value")
	}
	if MapErr(run, success, skip) != success {
		t.Fatal("inactive mapErr changed value")
	}
}

func TestTaggedCallbackFailures(t *testing.T) {
	n := intIndex(1)
	run := resolveTestCallback
	failure := runtimeError("stopped")
	fail := testCallback(func(...object.Object) object.Object { return failure })
	for _, tc := range []struct {
		fn    func(ResolveCallback, ...object.Object) object.Object
		value object.Object
	}{
		{Map, Some(n)}, {Map, Ok(n)}, {MapErr, Err(n)}, {AndThen, Some(n)}, {OrElse, None()},
	} {
		assertError(t, tc.fn(run, tc.value, n), "invalid callback")
		if tc.fn(run, tc.value, fail) != failure {
			t.Fatal("lost callback error")
		}
	}
	invalid := testCallback(func(...object.Object) object.Object { return nil })
	assertError(t, MapErr(run), "wrong number of arguments to `mapErr`. got=0, want=2")
	assertError(t, MapErr(run, n, fail), "argument 1 to `mapErr` must be RESULT, got INTEGER")
	assertError(t, MapErr(run, Err(n), invalid), "mapErr callback must return a non-null value")
	assertError(t, AndThen(run, Some(n), invalid), "andThen callback must return Option")
}
