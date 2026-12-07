package engine

import "testing"

func TestNamedFunctionDeclarations(t *testing.T) {
	s := NewSession(Options{})
	for _, tc := range []struct{ source, want string }{
		{"fn add(a, b) { a + b }; add(20, 22)", "42"},
		{"fn identity(x) { x } let old = identity; fn identity(x) { 0 } (old(42), identity(42))", "(42, 0)"},
		{"fn outer(x) { fn inner() { x }; inner }; outer(42)()", "42"},
		{"let twice = macro(x) { x + x }; fn double(x) { twice(x) }; double(21)", "42"},
		{"let mut n = 0; fn ignore(lazy x) { 42 }; ignore(n = n + 1); n", "0"},
	} {
		assertValue(t, s.Execute("named.mk", tc.source), tc.want)
	}
}

func TestNamedFunctionsTypedExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "fn add(a:i64,b:i64)->i64{a+b}; add(20,22)", "42")
	executeTypedWant(t, s, "fn fact(n:i64)->i64{if(n==0){1}else{n*fact(n-1)}}; fact(5)", "120")
	executeTypedWant(t, s, "fn identity[T](x:T)->T{x}; (identity[i64](42),identity(\"text\"))", "(42, text)")
	executeTypedWant(t, s, "interface Reader{method read()->i64}; fn read[T:Reader](x:T)->i64{x.read()}; struct P{x:i64}; impl P: Reader {method read(self){self.x}}; read[P](new P{x:42})", "42")
	executeTypedWant(t, s, "[new P{x:42}].map(read)", "[42]")
	executeTypedWant(t, s, "let old=add; fn add(a:i64,b:i64)->i64{a-b}; (old(20,22),add(20,22))", "(42, -2)")
	executeTypedWant(t, s, "fn outer(x:i64)->fn()->i64{fn inner()->i64{x}; inner}; outer(42)()", "42")
	typedFailureWant(t, s, "read(1)", "does not satisfy interface Reader")
	executeTypedWant(t, s, "read(new P{x:42})", "42")
}
