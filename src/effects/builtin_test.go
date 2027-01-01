package effects

import (
	"slices"
	"testing"
)

func TestBuiltinEffects(t *testing.T) {
	for _, tc := range []struct {
		names []string
		want  []Kind
	}{
		{[]string{"readFile", "read_file", "fsReadBytes"}, []Kind{FileRead}},
		{[]string{"writeFile", "write_file", "fsWriteBytes"}, []Kind{FileWrite}},
		{[]string{"inputStream", "input_stream"}, []Kind{Stdin}},
		{[]string{"input"}, []Kind{Stdin, Stdout}},
		{[]string{"print"}, []Kind{Stdout}},
		{[]string{"args"}, []Kind{Arguments}},
		{[]string{"next", "collect"}, []Kind{Stdin, StateWrite, Unknown}},
		{[]string{"use", "close"}, []Kind{Stdin, StateWrite}},
		{[]string{"fold", "find", "any", "all"}, []Kind{Unknown}},
		{[]string{"map", "filter", "flatMap", "Iterator.unfold"}, nil},
		{[]string{"int", "dense_div", "dense_matmul"}, []Kind{ArithmeticFailure}},
		{[]string{"timeParseDate", "timeParseInstant", "timeFormatInstant", "mathLog", "bytesSHA256", "len", "push", "to_array", "map_err"}, nil},
		{[]string{"hostCallI64"}, []Kind{Clock, Random, StateRead, StateWrite, Unknown}},
		{[]string{"", "import", "clock", "random", "mapErr", "toArray", "futureOperation"}, []Kind{Unknown}},
	} {
		for _, name := range tc.names {
			if got := builtinEffects(name); !slices.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Errorf("builtinEffects(%q) = %v, want %v", name, got, tc.want)
			}
		}
	}
}

func TestCallbackBuiltin(t *testing.T) {
	for _, name := range []string{"map", "map_err", "filter", "sort", "and_then", "or_else", "use", "fold", "find", "any", "all", "flatMap", "Iterator.unfold"} {
		if !callbackBuiltin(name) {
			t.Errorf("missing callback for %q", name)
		}
	}
	for _, name := range []string{"mapErr", "andThen", "take", "print", "unknown"} {
		if callbackBuiltin(name) {
			t.Errorf("unexpected callback for %q", name)
		}
	}
}
