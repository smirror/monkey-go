package methods

import "testing"

func TestPublicMethodNamesAndInternalOperations(t *testing.T) {
	for name, expected := range map[string]string{"get":"get", "toArray":"to_array", "toMatrix":"to_matrix", "isSome":"is_some", "read":"read_ref", "write":"write_ref"} {
		op, ok := Operation(name)
		if !ok || op != expected || !IsIntrinsicOperation(op) {
			t.Fatalf("method %q: %q, %v", name, op, ok)
		}
	}
	if _, ok := Operation("to_array"); ok || IsIntrinsicOperation("ref") || IsIntrinsicOperation("print") {
		t.Fatal("free functions or legacy spellings conflated with methods")
	}
}
