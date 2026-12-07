package typecheck_test

import "testing"

func TestExplicitGenericFunctions(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let id = fn[T](x: T) -> T { x }; [id(1), id(\"s\")]", "Array[Union[String,i64]]"},
		{"fn id[T](x: T) { x }; id", "fn[T](T)->T"},
		{"fn id[T](x: T) { x }; [id(1), id(\"s\")]", "Array[Union[String,i64]]"},
		{"fn id[T](x: T) { x }; id[String](\"s\")", "String"},
		{"fn wrap[T](x: T) { some(x) }; wrap(1)", "Option[i64]"},
		{"fn[T](x: T) { x }(1)", "i64"},
		{"fn outer[T](x: T) { fn inner[U](y: U) { (x, y) }; inner(true) }; outer(1)", "Tuple[i64,Bool]"},
		{"interface Reader{method read()->i64}; fn read[T:Reader](x:T){x.read()}; struct P{x:i64}; impl P: Reader {method read(self){self.x}}; read(new P{x:42})", "i64"},
		{"let first = fn[T,U](x: T, y: U) -> T { x }; first(1,\"s\")", "i64"},
		{"let wrap = fn[T](x: T) -> Option[T] { some(x) }; wrap(1)", "Option[i64]"},
		{"let empty = fn[T]() -> Array[T] { [] }; let xs: Array[i64] = empty(); xs", "Array[i64]"},
		{"let maybe = fn[T](x: T) -> T | None { x }; maybe(1)", "Union[None,i64]"},
		{"let repeat = fn[T](x: T, n: i64) -> T { if (n == 0) { x } else { repeat(x, n - 1) } }; repeat(\"s\",3)", "String"},
		{"let repeat = fn[T](x: T, n: i64) -> T { if (n == 0) { return x; }; repeat(x, n - 1) }; [repeat(1,3), repeat(\"s\",3)]", "Array[Union[String,i64]]"},
		{"let wrap = fn[T](x: T) -> Option[T] { let inner = fn(y: T) -> T { y }; some(inner(x)) }; wrap(1); wrap(\"s\")", "Option[String]"},
		{"let f = fn[T](x: T) -> T { let inner = fn[U](y: U) -> U { y }; inner(x) }; f(true)", "Bool"},
		{"let f = fn[T](x: T) -> T { let inner = fn[T](y: T) -> T { y }; inner(1); inner(x) }; f(\"s\")", "String"},
		{"let f = fn[T](lazy x: T) -> T { x }; f(1)", "i64"},
		{"let id = fn[T](x: T) -> T { x }; let f: fn(i64) -> i64 = id; f(1)", "i64"},
		{"let make = macro(name: ident) { let name = fn[T](x: T) -> T { x }; }; make(id); id(1)", "i64"},
		{"let id = fn[T](x: T) -> T { x };", "fn[T](T)->T"},
		{"fn[T](x: T) -> T { x }", "fn[T](T)->T"},
		{"fn[T](x: T) -> T { x }(1)", "i64"},
		{"let make = fn() { let id = fn[T](x: T) -> T { x }; }; let f = make(); f(1); f(\"text\")", "String"},
		{"let make = macro(name: ident) { let name = fn[T](x: T) -> T { x }; }; let alias = make(id); alias(1); alias(\"text\")", "String"},
		{"let outer = fn(x: i64) { let keep = fn[T](y: T) -> i64 { x }; keep(true) }; outer(1)", "i64"},
		{"let outer = fn[T](x: T) -> T { let inner = fn[T](y: T) -> T { y }; let get = fn() { x }; get() }; outer(1)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestExplicitGenericFunctionRejections(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let f = fn[T](x: T) -> T { 1 }; f(1)", "cannot assign i64 to T"},
		{"let f = fn[T](x: T) -> String { x }; f(\"s\")", "cannot assign T to String"},
		{"let f = fn[T](x: T) -> T { f(1) }; f(1)", "cannot assign i64 to T"},
		{"let f = fn[T](x: T) -> T { x + x }; f(1)", "annotate ambiguous operands"},
		{"let f = fn[T](x: T) -> T { let inner = fn(y: T) -> T { y }; inner(1) }; f(1)", "cannot assign i64 to T"},
		{"fn f[T](x: T) { f(x) }; f(1)", "cannot infer generic result type"},
		{"fn f[T](x: T) { [] }; f(1)", "cannot infer generic result type"},
		{"let f = fn[T](x) { x }; f(1)", "cannot infer generic parameter type"},
		{"let mut f = fn[T](x: T) -> T { x }; f(1)", "require an immutable let"},
		{"let f: fn(i64)->i64 = fn[T](x: T) -> T { x }; f(1)", "monomorphic binding annotation"},
		{"let f = fn[T](x: i64) -> i64 { x }; f(1)", "must occur in the function signature"},
		{"let f = fn[i64](x: i64) -> i64 { x }; f(1)", "reserved type parameter name"},
		{"let f = fn[T](x: T[i64]) -> T { x }; f(1)", "takes no type arguments"},
		{"let f = fn[T](x: T) -> T { x }; let n: T = 1", "unknown or unsupported type: T"},
		{"let empty = fn[T]() -> Array[T] { [] }; empty()", "cannot infer type"},
		{"let outer = fn(x) { let f = fn[T](y: T) -> T { x }; f(1) };", "escapes into enclosing binding"},
		{"let mut xs = []; let put = fn[T](x: T) -> Unit { xs = xs.push(x); () };", "escapes into enclosing binding"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
