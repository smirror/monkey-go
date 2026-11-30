package builtin

import (
	"math"
	"monkey-go/object"
	"strconv"
	"testing"
	"unicode/utf8"
)

func TestStringIndex(t *testing.T) {
	for _, tc := range []struct {
		text string
		i    int64
		want string
	}{
		{"hello", 0, "h"},
		{"hello", 4, "o"},
		{"こんにちは", 1, "ん"},
		{"a🙂日", 1, "🙂"},
		{"e\u0301", 1, "\u0301"},
		{"🇯🇵", 1, "🇵"},
		{"a\x00b", 1, "\x00"},
		{"\xffあ", 0, "\xff"},
		{"\xffあ", 1, "あ"},
	} {
		assertValue(t, StringIndex(stringValue(tc.text), &object.Integer{Value: tc.i}), object.STRING_OBJ, tc.want)
	}
}

func TestStringIndexBounds(t *testing.T) {
	for _, tc := range []struct {
		text string
		i    int64
	}{
		{"", 0}, {"a", -1}, {"日", 1},
		{"🙂", math.MaxInt64}, {"🙂", math.MinInt64},
	} {
		assertError(t, StringIndex(stringValue(tc.text), &object.Integer{Value: tc.i}),
			"string index out of bounds: "+strconv.FormatInt(tc.i, 10))
	}
}

func TestStringIndexType(t *testing.T) {
	for _, value := range []object.Object{
		&object.Float{Value: 0}, &object.Boolean{}, &object.String{}, &object.Null{},
	} {
		assertError(t, StringIndex(stringValue("a"), value), "string index must be INTEGER, got "+string(value.Type()))
	}
}

func TestIndexMatchesSplitAndRuneCount(t *testing.T) {
	for _, text := range []string{"", "ASCII", "日本🙂e\u0301🇯🇵", "\x00\xffあ"} {
		parts := Split(stringArguments(text, "")...).(*object.Array).Elements
		if len(parts) != utf8.RuneCountInString(text) {
			t.Fatalf("split count does not match code point count for %q", text)
		}
		for i, part := range parts {
			index := &object.Integer{Value: int64(i)}
			assertValue(t, StringIndex(stringValue(text), index), object.STRING_OBJ, part.Inspect())
		}
	}
}
