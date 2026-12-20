package typecheck_test

import "testing"

func TestExplicitTypeArgumentCalls(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let id = fn[T](x: T) -> T { x }; id[i64](1)", "i64"},
		{"let id = fn[T](x: T) -> T { x }; id[f64](1)", "f64"},
		{"let id = fn[T](x: T) -> T { x }; id[Array[i64]]([])", "Array[i64]"},
		{"let id = fn[T](x: T) -> T { x }; id[HashMap[String,i64]]({})", "HashMap[String,i64]"},
		{"let id = fn[T](x: T) -> T { x }; id[i64 | None](none())", "Union[None,i64]"},
		{"let first = fn[T,U](x: T, y: U) -> T { x }; first[String,i64](\"s\",1)", "String"},
		{"let empty = fn[T]() -> Array[T] { [] }; empty[i64]()", "Array[i64]"},
		{"let id = fn[T](x: T) -> T { x }; let i64 = \"value\"; id[i64](1)", "i64"},
		{"let f = fn[T](x: T,n: i64) -> T { if (n == 0) { x } else { f[T](x,n-1) } }; f[String](\"s\",2)", "String"},
		{"let id = fn[T](x: T) -> T { x }; let outer = fn[U](x: U) -> U { id[U](x) }; outer[Bool](true)", "Bool"},
		{"let id = fn[T](x: T) -> T { x }; let m = macro(i64) { id[i64](1) }; m(2)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestExplicitTypeArgumentErrors(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let id = fn[T](x: T) -> T { x }; id[String](1)", "cannot assign i64 to String"},
		{"let id = fn[T](x: T) -> T { x }; id[i64,String](1)", "wrong number of type arguments"},
		{"let id = fn[T](x: T) -> T { x }; id[Missing](1)", "unknown or unsupported type"},
		{"let f = fn(x: i64) { x }; f[i64](1)", "require declared generic parameters"},
		{"some[i64 | None](1)", "require declared generic parameters"},
		{"let f = fn[T](x: T) -> T { f[i64](1) }; f[i64](1)", "recursive calls must preserve"},
		{"let a = [fn(x: i64) { x }]; let i = 0; a[i](1)", "cannot call"},
		{"let a = [fn(x: i64) { x }]; let i = 0; a[i | i](1)", "cannot call"},
		{"let a = [fn(x: i64) { x }]; let i = 0; a[i | missing](1)", "identifier not found: missing"},
		{"let id = fn[T](x: T) -> T { x }; let id = [1]; let i = 0; id[i](1)", "cannot call"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
