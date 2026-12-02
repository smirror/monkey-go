package builtin

import (
	"math"
	"monkey-go/src/object"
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
		{"abc", -1, "c"},
		{"abc", -2, "b"},
		{"abc", -3, "a"},
		{"a", -1, "a"},
		{"こんにちは", -2, "ち"},
		{"a🙂日", -2, "🙂"},
		{"e\u0301", -1, "\u0301"},
		{"🇯🇵", -1, "🇵"},
		{"あ\xff", -1, "\xff"},
		{"\xffあ", -2, "\xff"},
		{"こんにちは", 1, "ん"},
		{"a🙂日", 1, "🙂"},
		{"e\u0301", 1, "\u0301"},
		{"🇯🇵", 1, "🇵"},
		{"a\x00b", 1, "\x00"},
		{"\xffあ", 0, "\xff"},
		{"\xffあ", 1, "あ"},
	} {
		assertSome(t, StringIndex(stringValue(tc.text), &object.Integer{Value: tc.i}), object.STRING_OBJ, tc.want)
	}
}

func TestStringIndexBounds(t *testing.T) {
	for _, tc := range []struct {
		text string
		i    int64
	}{
		{"", 0}, {"", -1}, {"a", -2}, {"日", 1},
		{"abc", -4}, {"日🙂本", -4},
		{"🙂", math.MaxInt64}, {"🙂", math.MinInt64},
	} {
		assertNone(t, StringIndex(stringValue(tc.text), &object.Integer{Value: tc.i}))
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
		assertIndexDirections(t, text, parts)
	}
}

func assertIndexDirections(t *testing.T, text string, parts []object.Object) {
	t.Helper()
	for i, part := range parts {
		for _, offset := range []int64{int64(i), int64(i) - int64(len(parts))} {
			index := &object.Integer{Value: offset}
			assertSome(t, StringIndex(stringValue(text), index), object.STRING_OBJ, part.Inspect())
		}
	}
	assertNone(t, StringIndex(stringValue(text), &object.Integer{Value: int64(len(parts))}))
	assertNone(t, StringIndex(stringValue(text), &object.Integer{Value: -int64(len(parts)) - 1}))
}

func FuzzStringIndexDirections(f *testing.F) {
	for _, text := range []string{"", "abc", "日🙂本", "e\u0301🇯🇵", "\xffあ\x00", "\xe3\x81", "\xf0\x9f\x99", "\x80\xbf\xc0"} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 256 {
			t.Skip()
		}
		parts := Split(stringArguments(text, "")...).(*object.Array).Elements
		assertIndexDirections(t, text, parts)
	})
}
