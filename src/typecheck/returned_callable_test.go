package typecheck_test

import "testing"

func TestReturnedQuantifiedCallableExplicitArguments(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let make = fn()->fn<T>(T)->T { fn<U>(x: U)->U { x } }; let f = make(); f<i64>(1); f<String>(\"s\")", "String"},
		{"let make = fn<T>(x: T)->fn<U>(U)->T { fn<U>(y: U)->T { x } }; let f = make<i64>(42); f<String>(\"s\")", "i64"},
		{"let make = fn()->fn<T>(T)->T { fn<U>(x: U)->U { x } }; let factory = make; let f = factory(); f<f64>(1)", "f64"},
		{"let f = fn(g: fn()->fn<T>(lazy T)->T)->i64 { let h = g(); h<i64>(if (true) { return 42; } else { 1 }) }; f(fn()->fn<T>(lazy T)->T { fn<U>(lazy x: U)->U { x } })", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestComputedExplicitSignature(t *testing.T) {
	const makeID = `fn make()->fn<T>(T)->T {fn<U>(x:U)->U{x}};`
	checkType(t, makeID+`(make())<String>("a")`, "String")
	checkType(t, makeID+`let fns=(make(),make());fns[0]<i64>(42)`, "i64")
	checkType(t, `fn stop()->Never{stop()};stop()<i64>(0)`, "Never")
	reject(t, makeID+`make()<String>(1)`, "cannot assign i64 to String")
	reject(t, makeID+`make()<i64,Bool,>(0)`, "type arguments")
	reject(t, makeID+`let fs=[make()];fs[0]<i64>(1)`, "handle None")
	reject(t, `fn f(){1};f()<i64>(1)`, "generic callable")
}

func TestReturnedGenericSignatureMustStillTypeCheck(t *testing.T) {
	reject(t, "let make = fn()->fn<T>(T)->T { fn(x: i64)->i64 { x } }; let f = make(); f<String>(\"s\")", "cannot assign")
	reject(t, "let make = fn()->fn<T>(T)->T { fn<U>(x: U)->U { x } }; let f = make(); f<String>(1)", "cannot assign i64 to String")
}
