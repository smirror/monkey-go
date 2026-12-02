package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func getOption(t *testing.T, result object.Object) *object.Option {
	t.Helper()
	option, ok := result.(*object.Option)
	if !ok {
		t.Fatalf("expected Option, got %T", result)
	}
	return option
}

func assertSome(t *testing.T, result object.Object, kind object.ObjectType, want string) {
	t.Helper()
	value, present := getOption(t, result).Get()
	if !present {
		t.Fatal("expected Some, got None")
	}
	assertValue(t, value, kind, want)
}

func assertNone(t *testing.T, result object.Object) {
	t.Helper()
	if _, present := getOption(t, result).Get(); present {
		t.Fatal("expected None, got Some")
	}
}

func TestOptionOperations(t *testing.T) {
	fallback := &object.Integer{Value: 99}
	zero := &object.Integer{}
	present := Some(zero)
	absent := None()
	assertSome(t, present, object.INTEGER_OBJ, "0")
	assertNone(t, absent)
	assertValue(t, IsSome(present), object.BOOLEAN_OBJ, "true")
	assertValue(t, IsSome(absent), object.BOOLEAN_OBJ, "false")
	assertValue(t, UnwrapOr(present, fallback), object.INTEGER_OBJ, "0")
	assertValue(t, UnwrapOr(absent, fallback), object.INTEGER_OBJ, "99")
	assertValue(t, TypeOf(present), object.STRING_OBJ, "OPTION")
	assertSome(t, Some(absent), object.OPTION_OBJ, "None")
}

func TestOptionMisuse(t *testing.T) {
	one := &object.Integer{Value: 1}
	assertError(t, Some(), "wrong number of arguments to `some`. got=0, want=1")
	assertError(t, Some(&object.Null{}), "some requires a non-null value")
	assertError(t, None(one), "wrong number of arguments to `none`. got=1, want=0")
	assertError(t, IsSome(), "wrong number of arguments to `is_some`. got=0, want=1")
	assertError(t, IsSome(one), "argument to `is_some` must be OPTION, got INTEGER")
	assertError(t, UnwrapOr(None()), "wrong number of arguments to `unwrap_or`. got=1, want=2")
	assertError(t, UnwrapOr(one, one), "argument 1 to `unwrap_or` must be OPTION or RESULT, got INTEGER")
}
