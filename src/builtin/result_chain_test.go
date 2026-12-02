package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestAndThenActive(t *testing.T) {
	call := testCallback(func(args ...object.Object) object.Object {
		return Ok(intIndex(args[0].(*object.Integer).Value + 1))
	})
	assertValue(t, AndThen(resolveTestCallback, Ok(intIndex(41)), call), object.RESULT_OBJ, "Ok(42)")
}

func TestOrElseActive(t *testing.T) {
	call := testCallback(func(args ...object.Object) object.Object {
		return Ok(args[0])
	})
	assertValue(t, OrElse(resolveTestCallback, Err(stringValue("missing")), call), object.RESULT_OBJ, "Ok(missing)")
}

func TestInactiveResultIsPreserved(t *testing.T) {
	call := testCallback(func(...object.Object) object.Object {
		t.Fatal("inactive callback invoked")
		return nil
	})
	failed := Err(stringValue("missing"))
	success := Ok(intIndex(42))
	if got := AndThen(resolveTestCallback, failed, call); got != failed {
		t.Fatal("inactive Err was replaced")
	}
	if got := OrElse(resolveTestCallback, success, call); got != success {
		t.Fatal("inactive Ok was replaced")
	}
}

func TestChainPreservesCallbackResultOrDiagnostic(t *testing.T) {
	for _, value := range []object.Object{Ok(Err(None())), Err(intIndex(1)), runtimeError("callback failed")} {
		call := testCallback(func(...object.Object) object.Object { return value })
		got := AndThen(resolveTestCallback, Ok(intIndex(0)), call)
		if got != value {
			t.Fatalf("callback result changed: %v", got)
		}
		got = OrElse(resolveTestCallback, Err(None()), call)
		if got != value {
			t.Fatalf("recovery result changed: %v", got)
		}
	}
}

func TestChainMisuse(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fn     func(ResolveCallback, ...object.Object) object.Object
		active object.Object
	}{
		{"and_then", AndThen, Ok(intIndex(1))},
		{"or_else", OrElse, Err(intIndex(1))},
	} {
		assertError(t, tc.fn(resolveTestCallback), "wrong number of arguments to `"+tc.name+"`. got=0, want=2")
		assertError(t, tc.fn(resolveTestCallback, intIndex(1), intIndex(2)), "argument 1 to `"+tc.name+"` must be RESULT, got INTEGER")
		assertError(t, tc.fn(resolveTestCallback, tc.active, intIndex(1)), "invalid callback")
		for _, raw := range []object.Object{nil, intIndex(1), None(), &object.Null{}} {
			call := testCallback(func(...object.Object) object.Object { return raw })
			assertError(t, tc.fn(resolveTestCallback, tc.active, call), tc.name+" callback must return RESULT")
		}
	}
}
