package builtin

import (
	"math"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"testing"
)

func TestHostI64(t *testing.T) {
	call := CallI64(func(name string, n int64) (int64, bool) { return n, name == "echo" })
	name, n := stringValue("echo"), &object.Integer{Value: math.MinInt64}
	assertValue(t, call(name, n), object.RESULT_OBJ, "Ok(-9223372036854775808)")
	assertValue(t, call(stringValue("unknown"), n), object.RESULT_OBJ, "Err(callback_failed)")
	assertValue(t, CallI64(nil)(name, n), object.RESULT_OBJ, "Err(permission_denied)")
	const invalid = "callI64 requires a String and an i64"
	assertError(t, call(name), invalid)
	assertError(t, call(name, name), invalid)
	assertError(t, call(n, n), invalid)
	for fn := range ModuleFunctions("std:host", fileio.Access{}) {
		checkPrimitiveArguments(t, fn)
		assertValue(t, fn.Value.Fn(name, n), object.RESULT_OBJ, "Err(permission_denied)")
	}
}
