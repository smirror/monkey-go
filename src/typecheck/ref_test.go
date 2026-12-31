package typecheck_test

import "testing"

func TestRemovedReferenceTypes(t *testing.T) {
	for _, source := range []string{
		"let r:Ref<i64>=1",
		"type Cell Ref<i64>",
		"struct Holder{cell:Ref<i64>}",
		"enum Box{Value(Ref<i64>)}",
		"fn f<T>(x:Ref<T>){x}",
	} {
		reject(t, source, "unknown or unsupported type")
	}
	reject(t, "ref(42)", "identifier not found: ref")
	reject(t, "(1).read()", "unknown method read")
	reject(t, "(1).write(2)", "unknown method write")
	checkType(t, "type Ref i64; let r:Ref=42; i64(r)", "i64")
	checkType(t, "let ref=fn(x:i64){x}; ref(42)", "i64")
}
