package methods

import "testing"

func TestPublicMethodNamesAndInternalOperations(t *testing.T) {
	for name, expected := range map[string]string{"get": "get", "toArray": "to_array", "toMatrix": "to_matrix", "isSome": "is_some"} {
		op, ok := Operation(name)
		if !ok || op != expected || !IsIntrinsicOperation(op) {
			t.Fatalf("method %q: %q, %v", name, op, ok)
		}
	}
	if _, ok := Operation("to_array"); ok || IsIntrinsicOperation("ref") || IsIntrinsicOperation("print") {
		t.Fatal("free functions or legacy spellings conflated with methods")
	}
}

func TestCallbackAndSequenceDispatch(t *testing.T) {
	for _, name := range []string{"map", "mapErr", "andThen", "orElse", "fold", "find", "any", "all"} {
		op, ok := Operation(name)
		if !ok || !IsIntrinsicOperation(op) {
			t.Fatalf("unregistered intrinsic %s", name)
		}
		if TypedSequence(op) {
			t.Errorf("%s must use callback dispatch, got %q", name, op)
		}
	}
	for _, name := range []string{"sum", "reshape", "broadcastTo"} {
		op, _ := Operation(name)
		if !TypedSequence(op) {
			t.Errorf("%s lost its checked sequence descriptor", name)
		}
	}
}

func TestRemovedSequenceConversionNames(t *testing.T) {
	for _, name := range []string{"toNestedArray", "toTensor", "to_nested_array", "to_tensor"} {
		if _, ok := Operation(name); ok || IsIntrinsicOperation(name) {
			t.Fatalf("removed conversion retained: %s", name)
		}
	}
}

func TestRemovedReferenceOperations(t *testing.T) {
	for _, name := range []string{"read", "write", "ref", "read_ref", "write_ref"} {
		if _, ok := Operation(name); ok || IsIntrinsicOperation(name) {
			t.Fatalf("removed Ref operation retained: %s", name)
		}
	}
}
