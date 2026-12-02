package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func stringValue(value string) *object.String {
	return &object.String{Value: value}
}

func stringArguments(values ...string) []object.Object {
	args := make([]object.Object, len(values))
	for i, value := range values {
		args[i] = stringValue(value)
	}
	return args
}

func assertStrings(t *testing.T, result object.Object, want []string) {
	t.Helper()
	array, ok := result.(*object.Array)
	if !ok {
		t.Fatalf("expected array, got %T", result)
	}
	if len(array.Elements) != len(want) {
		t.Fatalf("array length = %d, want %d", len(array.Elements), len(want))
	}
	for i, value := range array.Elements {
		assertValue(t, value, object.STRING_OBJ, want[i])
	}
}

func TestSplit(t *testing.T) {
	for _, tc := range []struct {
		text, sep string
		want      []string
	}{
		{"a,b,c", ",", []string{"a", "b", "c"}},
		{",a,,b,", ",", []string{"", "a", "", "b", ""}},
		{"日本🙂語", "", []string{"日", "本", "🙂", "語"}},
		{"e\u0301", "", []string{"e", "\u0301"}},
		{"東京・大阪・京都", "・", []string{"東京", "大阪", "京都"}},
		{"a", "missing", []string{"a"}},
		{"", ",", []string{""}},
		{"", "", []string{}},
		{"\xffあ", "", []string{"\xff", "あ"}},
	} {
		assertStrings(t, Split(stringArguments(tc.text, tc.sep)...), tc.want)
	}
}

func TestReplace(t *testing.T) {
	for _, tc := range []struct {
		text, old, replacement, want string
	}{
		{"aaa", "aa", "b", "ba"},
		{"猫と猫", "猫", "犬", "犬と犬"},
		{"a🙂", "", "-", "-a-🙂-"},
		{"", "", "x", "x"},
		{"a", "a", "", ""},
		{"abc", "missing", "x", "abc"},
	} {
		result := Replace(stringArguments(tc.text, tc.old, tc.replacement)...)
		assertValue(t, result, object.STRING_OBJ, tc.want)
	}
}

func TestStringTransforms(t *testing.T) {
	for _, tc := range []struct {
		fn          object.BuiltinFunction
		input, want string
	}{
		{Trim, "\t \u3000日本\u00a0\r\n", "日本"},
		{Trim, "a b", "a b"},
		{Trim, " \n\t", ""},
		{Trim, "", ""},
		{Upper, "école 日本 abc", "ÉCOLE 日本 ABC"},
		{Upper, "ß", "ß"},
		{Upper, "", ""},
		{Lower, "ÉCOLE 日本 ABC", "école 日本 abc"},
		{Lower, "İ", "i"},
		{Lower, "", ""},
	} {
		original := stringValue(tc.input)
		assertValue(t, tc.fn(original), object.STRING_OBJ, tc.want)
		assertValue(t, original, object.STRING_OBJ, tc.input)
	}
}

func TestStringFunctionsArity(t *testing.T) {
	one := stringValue("a")
	for _, tc := range []struct {
		fn   object.BuiltinFunction
		name string
	}{
		{Trim, "trim"}, {Upper, "upper"}, {Lower, "lower"},
	} {
		assertError(t, tc.fn(), "wrong number of arguments to `"+tc.name+"`. got=0, want=1")
		assertError(t, tc.fn(one, one), "wrong number of arguments to `"+tc.name+"`. got=2, want=1")
	}
	assertError(t, Split(one), "wrong number of arguments to `split`. got=1, want=2")
	assertError(t, Split(one, one, one), "wrong number of arguments to `split`. got=3, want=2")
	assertError(t, Replace(one, one), "wrong number of arguments to `replace`. got=2, want=3")
	assertError(t, Replace(one, one, one, one), "wrong number of arguments to `replace`. got=4, want=3")
}

func TestStringFunctionsArgumentTypes(t *testing.T) {
	text := stringValue("a")
	integer := &object.Integer{Value: 1}
	absent := &object.Null{}
	assertError(t, Trim(integer), "argument 1 to `trim` must be STRING, got INTEGER")
	assertError(t, Upper(absent), "argument 1 to `upper` must be STRING, got NULL")
	assertError(t, Lower(integer), "argument 1 to `lower` must be STRING, got INTEGER")
	assertError(t, Split(integer, text), "argument 1 to `split` must be STRING, got INTEGER")
	assertError(t, Split(text, integer), "argument 2 to `split` must be STRING, got INTEGER")
	assertError(t, Replace(integer, text, text), "argument 1 to `replace` must be STRING, got INTEGER")
	assertError(t, Replace(text, integer, text), "argument 2 to `replace` must be STRING, got INTEGER")
	assertError(t, Replace(text, text, absent), "argument 3 to `replace` must be STRING, got NULL")
}
