package typecheck_test

import "testing"

func TestFunctionAndCallbackInference(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let add = fn(a: i64, b: i64) { a + b }; add(1, 2)", "i64"},
		{"fn(x) { x + 1 }(2)", "i64"},
		{"let f: fn(i64) -> i64 = fn(x) { x + 1 }; f(2)", "i64"},
		{"let id = fn(x) { x }; [id(1), id(\"s\")]", "Array[Union[String,i64]]"},
		{"let n = 1; let add = fn(x: i64) { n + x }; add(2)", "i64"},
		{"let fact = fn(n: i64) -> i64 { if (n == 0) { 1 } else { n * fact(n - 1) } }; fact(5)", "i64"},
		{"let f = fn(lazy x: i64) -> i64 { x }; f(1)", "i64"},
		{"let f = fn(lazy x: i64) -> i64 { x }; f(if (true) { return 42; })", "i64"},
		{"let f = fn() { return 42; }; f()", "i64"},
		{"fn() -> Array[i64] { [] }()", "Array[i64]"},
		{"map([1, 2], fn(x) { x + 1 })", "Array[i64]"},
		{"filter([1, 2], fn(x) { x > 1 })", "Array[i64]"},
		{"sort([2, 1], fn(x, y) { x < y })", "Array[i64]"},
		{"sort([1, 2.0])", "Array[Union[f64,i64]]"},
		{"and_then(ok(1), fn(x) { ok(string(x)) })", "Result[String,Never]"},
		{"or_else(err(\"bad\"), fn(e) { ok(len(e)) })", "Result[i64,Never]"},
		{"let f = fn(x: i64) { fn(y: i64) { x + y } }; f(1)(2)", "i64"},
		{"let apply = fn(f: fn(i64) -> i64, x: i64) { f(x) }; apply(fn(x) { x + 1 }, 2)", "i64"},
		{"let twice = macro(x) { x + x }; let f = fn(x: i64) { twice(x) }; f(21)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestFunctionInferenceErrors(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let add = fn(a, b) { a + b }; add(1, 2)", "annotate ambiguous operands"},
		{"let f = fn(x: i64) { x }; f(\"bad\")", "cannot assign String to i64"},
		{"let f = fn(x: i64) { x }; f()", "wrong number"},
		{"fn() -> i64 { \"bad\" }", "cannot assign String to i64"},
		{"let mut id = fn(x) { x }; id(1); id(\"bad\")", "cannot assign String to i64"},
		{"let mut xs = []; let put = fn(x) { xs = push(xs, x); }; put(1); put(\"s\")", "cannot assign String to i64"},
		{"filter([1], fn(x) { x })", "cannot assign i64 to Bool"},
		{"map([1], fn(x, y) { x })", "parameter count"},
		{"sort([1, \"s\"])", "sort requires"},
		{"and_then(ok(1), fn(x) { x })", "callback must return Result"},
		{"let f = fn(g) { g(1) }; f(fn(x) { x })", "annotate callable parameters"},
		{"let f: fn(lazy i64) -> i64 = fn(x: i64) { x }; f(1)", "cannot assign"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}

func TestScalarBuiltinSignatures(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"int(\"1\")", "i64"},
		{"float(1)", "f64"},
		{"string(true)", "String"},
		{"split(\"a,b\", \",\")", "Array[String]"},
		{"replace(\"a\", \"a\", \"b\")", "String"},
		{"trim(\" a \")", "String"},
		{"type(1)", "String"},
		{"args()", "Array[String]"},
		{"print(1, true)", "Unit"},
		{"read_file(\"x\")", "Result[String,String]"},
		{"write_file(\"x\", \"a\")", "Result[i64,String]"},
		{"input()", "Result[Option[String],String]"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	reject(t, "int([])", "cannot convert")
	reject(t, "import(\"x.mk\")", "no static signature")
}
