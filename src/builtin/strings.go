package builtin

import (
	"monkey-go/src/object"
	"strings"
	"unicode/utf8"
)

// Split returns substrings, retaining empty fields. An empty separator
// splits after each UTF-8 decoding unit (one code point for valid UTF-8).
func Split(args ...object.Object) object.Object {
	return applyStrings("split", 2, args, splitText)
}

func splitText(values []string) object.Object {
	text, sep := values[0], values[1]
	var count int
	if sep == "" {
		count = utf8.RuneCountInString(text)
	} else {
		count = strings.Count(text, sep) + 1
	}
	elements := make([]object.Object, 0, count)
	for part := range strings.SplitSeq(text, sep) {
		elements = append(elements, &object.String{Value: part})
	}
	return &object.Array{Elements: elements}
}

func stringArray(parts []string) *object.Array {
	elements := make([]object.Object, len(parts))
	for i, part := range parts {
		elements[i] = &object.String{Value: part}
	}
	return &object.Array{Elements: elements}
}

// Replace replaces all non-overlapping occurrences of old with replacement.
func Replace(args ...object.Object) object.Object {
	return applyStrings("replace", 3, args, replaceText)
}

func replaceText(values []string) object.Object {
	return &object.String{Value: strings.ReplaceAll(values[0], values[1], values[2])}
}

func Trim(args ...object.Object) object.Object {
	return transformString("trim", args, strings.TrimSpace)
}

func Upper(args ...object.Object) object.Object {
	return transformString("upper", args, strings.ToUpper)
}

func Lower(args ...object.Object) object.Object {
	return transformString("lower", args, strings.ToLower)
}

func transformString(name string, args []object.Object, transform func(string) string) object.Object {
	return unary(name, args, func(value object.Object) object.Object {
		text, ok := value.(*object.String)
		if !ok {
			return stringArgumentError(name, 1, value)
		}
		return &object.String{Value: transform(text.Value)}
	})
}

func applyStrings(name string, arity int, args []object.Object, operation func([]string) object.Object) object.Object {
	if len(args) != arity {
		return runtimeError("wrong number of arguments to `%s`. got=%d, want=%d", name, len(args), arity)
	}
	values := make([]string, len(args))
	for i, arg := range args {
		text, ok := arg.(*object.String)
		if !ok {
			return stringArgumentError(name, i+1, arg)
		}
		values[i] = text.Value
	}
	return operation(values)
}

func stringArgumentError(name string, position int, value object.Object) object.Object {
	return runtimeError("argument %d to `%s` must be STRING, got %s", position, name, value.Type())
}

func Contains(args ...object.Object) object.Object {
	if len(args) == 2 {
		if table, ok := args[0].(*object.HashMap); ok {
			return hashContains(table, args[1])
		}
	}
	return stringPredicate("contains", args, strings.Contains)
}

func StartsWith(args ...object.Object) object.Object {
	return stringPredicate("startsWith", args, strings.HasPrefix)
}

func EndsWith(args ...object.Object) object.Object {
	return stringPredicate("endsWith", args, strings.HasSuffix)
}

func stringPredicate(name string, args []object.Object, test func(string, string) bool) object.Object {
	return applyStrings(name, 2, args, func(values []string) object.Object {
		return &object.Boolean{Value: test(values[0], values[1])}
	})
}
