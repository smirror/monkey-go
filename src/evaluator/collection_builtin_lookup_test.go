package evaluator

import "testing"

func TestCollectionBuiltinLookup(t *testing.T) {
	for _, name := range []string{"iter", "take", "collect", "enumerate", "zip", "entries", "keys", "values", "len", "get", "contains", "remove", "merge"} {
		fn, ok := LookupCollectionBuiltin(name)
		if !ok || fn == nil || fn != builtins[name] {
			t.Fatal("wrong builtin", name)
		}
	}
	for _, name := range []string{"print", "input", "import", "map", "filter", "flatMap", "read_file", "missing"} {
		if _, ok := LookupCollectionBuiltin(name); ok {
			t.Fatal("ungranted builtin", name)
		}
	}
}
