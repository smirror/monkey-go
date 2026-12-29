package typecheck_test

import "testing"

func TestQuantifiedTypeRendering(t *testing.T) {
	checkType(t, "let id = fn(x) { x }; id", "fn<T1>(T1)->T1")
	checkType(t, "fn<T>(x: T)->fn<T>(T)->T { fn<T>(y: T)->T { y } }", "fn<T>(T)->fn<T_>(T_)->T_")
	checkType(t, "let n: Unit = (); n", "Unit")
}

func TestInvalidQuantifiedAnnotations(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let f: fn<i64>(i64)->i64 = none()", "reserved type parameter name"},
		{"let f: fn<T>(T)->Missing = none()", "unknown or unsupported type"},
		{"let f = fn<T>(x: Missing)->T { x };", "unknown or unsupported type"},
		{"let f = fn<T>(x: T)->Missing { x };", "unknown or unsupported type"},
		{"let f: fn<T>(i64)->i64 = none()", "must occur in the function signature"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
