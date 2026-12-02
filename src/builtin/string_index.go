package builtin

import (
	"monkey-go/src/object"
	"unicode/utf8"
)

// StringIndex implements optional string lookup for the interpreter and
// future engines. It walks UTF-8 without allocating a []rune copy. Invalid UTF-8
// bytes count as single decoding units, as in len, and retain their bytes.
// Negative indices count from the end (-1 is the last decoding unit).
// A valid Integer index produces Some(String) or None, never NULL or an
// out-of-bounds diagnostic.
func StringIndex(text *object.String, index object.Object) object.Object {
	integer, ok := index.(*object.Integer)
	if !ok {
		return runtimeError("string index must be INTEGER, got %s", index.Type())
	}
	if value, ok := codePointAt(text.Value, integer.Value); ok {
		return someValue(&object.String{Value: value})
	}
	return &object.Option{}
}

func codePointAt(text string, index int64) (string, bool) {
	if index < 0 {
		return codePointFromEnd(text, index)
	}
	for offset := range text {
		if index == 0 {
			_, size := utf8.DecodeRuneInString(text[offset:])
			return text[offset : offset+size], true
		}
		index--
	}
	return "", false
}

// Walk backward directly rather than counting the entire string first.
// Incrementing a negative index avoids negating MinInt64.
func codePointFromEnd(text string, index int64) (string, bool) {
	for len(text) > 0 {
		_, size := utf8.DecodeLastRuneInString(text)
		start := len(text) - size
		if index == -1 {
			return text[start:], true
		}
		text = text[:start]
		index++
	}
	return "", false
}
