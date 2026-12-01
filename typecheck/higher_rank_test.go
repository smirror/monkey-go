package typecheck_test

import "testing"

func TestHigherRankValues(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let id = fn[T](x: T) -> T { x }; let use = fn(f: fn[U](U)->U) -> Array[i64 | String] { [f(1), f(\"text\")] }; use(id)", "Array[Union[String,i64]]"},
		{"let id = fn(x) { x }; let use = fn(f: fn[T](T)->T) -> String { f(1); f(\"text\") }; use(id)", "String"},
		{"let use = fn(f: fn[T](T)->T) -> String { f[i64](1); f[String](\"text\") }; use(fn[U](x: U)->U { x })", "String"},
		{"let make = fn() -> fn[T](T)->T { fn[U](x: U)->U { x } }; let f = make(); f(1); f(\"text\")", "String"},
		{"let make = fn() -> fn[T](T)->T { fn[U](x: U)->U { x } }; let f: fn[T](T)->T = make(); f[String](\"text\")", "String"},
		{"let id = fn[T](x: T)->T { x }; let alias = id; alias(1); alias(\"text\")", "String"},
		{"let id = fn(x) { x }; let alias = id; alias(1); alias(\"text\")", "String"},
		{"let id = fn[T](x: T)->T { x }; let alias = id; alias[String](\"text\")", "String"},
		{"let id: fn[U](U)->U = fn[T](x: T)->T { x }; id(1)", "i64"},
		{"let mut id: fn[T](T)->T = fn[U](x: U)->U { x }; id(1); id = fn[V](x: V)->V { x }; id(\"text\")", "String"},
		{"let id = fn[T](x: T)->T { x }; let f = fn(g: fn[T](T)->T) -> fn[U](U)->U { g }; let returned = f(id); returned(1); returned(true)", "Bool"},
		{"let f = fn[T](x: T)->fn[U](U)->T { fn[U](y: U)->T { x } }; let g = f(1); g(\"s\"); g(true)", "i64"},
		{"let id = fn[T](x: T)->T { x }; let f = fn(g: fn(fn[T](T)->T)->String)->String { g(id) }; f(fn(g: fn[U](U)->U)->String { g(1); g(\"s\") })", "String"},
		{"let id = fn[T](x: T)->T { x }; let f: fn(i64)->i64 = id; f(1)", "i64"},
		{"let id = fn[T](x: T)->T { x }; map([1, 2], id)", "Array[i64]"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestHigherRankRejections(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let use = fn(f: fn[T](T)->T)->String { f(\"s\") }; use(fn(x: i64)->i64 { x })", "cannot assign"},
		{"let id: fn[T](T)->T = fn(x: i64)->i64 { x }; id(\"s\")", "cannot assign"},
		{"let id = fn[T](x: T)->T { x }; let mut alias = id; alias(1); alias(\"s\")", "cannot assign String to i64"},
		{"let use = fn(f: fn[T](lazy T)->T)->i64 { f(1) }; use(fn[T](x: T)->T { x })", "cannot assign"},
		{"let use = fn(f: fn[T](T)->T)->i64 { f(1) }; use(fn[T](x: T)->T { 1 })", "cannot assign i64 to T"},
		{"let mut xs = []; let f = fn[T](x: T)->Unit { xs = push(xs, x); () };", "escapes into enclosing binding"},
		{"let f = fn(x: fn[T](i64)->i64) { x(1) };", "must occur in the function signature"},
		{"let f = fn(x: fn[T](T)->T) { x(1) }; f(fn(x) { x })", "cannot assign"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
