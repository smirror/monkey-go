package builtin

import (
	"monkey-go/object"
	"unicode/utf8"
)

// StringIndex implements string subscripting for the interpreter and future
// engines. It walks UTF-8 without allocating a []rune copy. Invalid UTF-8
// bytes count as single decoding units, as in len, and retain their bytes.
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
		return "", false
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
