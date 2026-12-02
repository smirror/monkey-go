package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestResultOperations(t *testing.T) {
	value := intIndex(42)
	failure := stringValue("not_found")
	success := Ok(value)
	failed := Err(failure)
	assertValue(t, success, object.RESULT_OBJ, "Ok(42)")
	assertValue(t, failed, object.RESULT_OBJ, "Err(not_found)")
	assertValue(t, IsOK(success), object.BOOLEAN_OBJ, "true")
	assertValue(t, IsOK(failed), object.BOOLEAN_OBJ, "false")
	assertNone(t, ErrorValue(success))
	assertSome(t, ErrorValue(failed), object.STRING_OBJ, "not_found")
	assertValue(t, UnwrapOr(success, intIndex(0)), object.INTEGER_OBJ, "42")
	assertValue(t, UnwrapOr(failed, intIndex(0)), object.INTEGER_OBJ, "0")
}

func TestResultNesting(t *testing.T) {
	assertValue(t, Ok(Err(None())), object.RESULT_OBJ, "Ok(Err(None))")
	assertValue(t, Err(Ok(intIndex(7))), object.RESULT_OBJ, "Err(Ok(7))")
	assertValue(t, UnwrapOr(Ok(None()), intIndex(9)), object.OPTION_OBJ, "None")
	assertSome(t, ErrorValue(Err(Ok(intIndex(3)))), object.RESULT_OBJ, "Ok(3)")
}

func TestResultMisuse(t *testing.T) {
	assertError(t, Ok(), "wrong number of arguments to `ok`. got=0, want=1")
	assertError(t, Err(intIndex(1), intIndex(2)), "wrong number of arguments to `err`. got=2, want=1")
	assertError(t, Ok(&object.Null{}), "ok requires an ordinary non-null value")
	assertError(t, Err(runtimeError("diagnostic")), "err requires an ordinary non-null value")
	assertError(t, IsOK(None()), "argument to `is_ok` must be RESULT, got OPTION")
	assertError(t, ErrorValue(None()), "argument to `error_value` must be RESULT, got OPTION")
}
