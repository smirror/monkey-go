package typecheck_test

import "testing"

func TestFunctionAndCallbackInference(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let add = fn(a: i64, b: i64) { a + b }; add(1, 2)", "i64"},
		{"fn(x) { x + 1 }(2)", "i64"},
		{"let f: fn(i64) -> i64 = fn(x) { x + 1 }; f(2)", "i64"},
		{"let id = fn(x) { x }; [id(1), id(\"s\")]", "Array<Union<String,i64>>"},
		{"let n = 1; let add = fn(x: i64) { n + x }; add(2)", "i64"},
		{"let fact = fn(n: i64) -> i64 { if (n == 0) { 1 } else { n * fact(n - 1) } }; fact(5)", "i64"},
		{"let f = fn(lazy x: i64) -> i64 { x }; f(1)", "i64"},
		{"let f = fn(lazy x: i64) -> i64 { x }; f(if (true) { return 42; })", "i64"},
		{"let f = fn() { return 42; }; f()", "i64"},
		{"fn() -> Array<i64> { [] }()", "Array<i64>"},
		{"[1, 2].map(fn(x) { x + 1 })", "Array<i64>"},
		{"[1, 2].filter(fn(x) { x > 1 })", "Array<i64>"},
		{"[2, 1].sort(fn(x, y) { x < y })", "Array<i64>"},
		{"[1, 2.0].sort()", "Array<Union<f64,i64>>"},
		{"ok(1).andThen(fn(x) { ok(string(x)) })", "Result<String,Never>"},
		{"err(\"bad\").orElse(fn(e) { ok(e.len()) })", "Result<i64,Never>"},
		{"let f = fn(x: i64) { fn(y: i64) { x + y } }; f(1)(2)", "i64"},
		{"let apply = fn(f: fn(i64) -> i64, x: i64) { f(x) }; apply(fn(x) { x + 1 }, 2)", "i64"},
		{"let twice = macro(x) { x + x }; let f = fn(x: i64) { twice(x) }; f(21)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestFunctionInferenceErrors(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let add = fn(a, b) { a + b }", "annotate ambiguous operands"},
		{"let f = fn(x: i64) { x }; f(\"bad\")", "cannot assign String to i64"},
		{"let f = fn(x: i64) { x }; f()", "wrong number"},
		{"fn() -> i64 { \"bad\" }", "cannot assign String to i64"},
		{"let mut id = fn(x) { x }; id(1); id(\"bad\")", "cannot assign String to i64"},
		{"let mut xs = []; let put = fn(x) { xs = xs.push(x); }; put(1); put(\"s\")", "cannot assign String to i64"},
		{"[1].filter(fn(x) { x })", "cannot assign i64 to Bool"},
		{"[1].map(fn(x, y) { x })", "parameter count"},
		{"[1, \"s\"].sort()", "sort requires"},
		{"ok(1).andThen(fn(x) { x })", "callback must return Result"},
		{"let f = fn(g) { g(1) }", "annotate callable parameters"},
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
		{"\"a,b\".split(\",\")", "Array<String>"},
		{"\"a\".replace(\"a\", \"b\")", "String"},
		{"\" a \".trim()", "String"},
		{"type(1)", "String"},
		{"args()", "Array<String>"},
		{"print(1, true)", "Unit"},
		{"read_file(\"x\")", "Result<String,String>"},
		{"write_file(\"x\", \"a\")", "Result<i64,String>"},
		{"input()", "Result<Option<String>,String>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	reject(t, "int([])", "cannot convert")
	reject(t, "import(\"x.mk\")", "module loading is disabled")
}

func TestOneShotStreams(t *testing.T) {
	checkType(t, "input_stream().collect().unwrapOr([])", "Array<String>")
	checkType(t, "input_stream().collect().unwrapOr([1])", "Union<Array<String>,Array<i64>>")
	checkType(t, "input_stream()", "Stream<String>")
	checkType(t, "input_stream().map(fn(x){x.len()}).next()", "Result<Option<i64>,String>")
	checkType(t, "input_stream().filter(fn(x){true}).take(2).collect()", "Result<Array<String>,String>")
	checkType(t, "input_stream().close()", "Result<Unit,String>")
	checkType(t, "fn id<T>(s:Stream<T>)->Stream<T>{s}; id(input_stream())", "Stream<String>")
	reject(t, "for x in input_stream() {}", "cannot iterate Stream")
	reject(t, "input_stream().iter()", "iter requires Array, Range or String")
	reject(t, "[].iter().next()", "requires Stream")
	reject(t, "input_stream().filter(fn(s){s})", "Bool")
	reject(t, "let a:Stream<i64>=input_stream()", "cannot assign")
	reject(t, "input_stream().take(true)", "i64")
}

func TestInlineLengthTypes(t *testing.T) {
	checkType(t, `fn keep(a:Array<i64>)->Array<i64> requires{a.len()>0} ensures(r){r.len()==a.len()}{a};keep([1])`, "Array<i64>")
	checkType(t, `fn f(x:Tuple<i64,Bool>)->Bool requires{x.len()==2}{true};f((1,true))`, "Bool")
	checkType(t, `fn f(x:Option<i64>)->i64 ensures(r){r==x.unwrapOr(0)}{x.unwrapOr(0)};f(none())`, "i64")
	reject(t, `fn f(x:String)->Bool requires{x.len()>0}{true}`, "Array or Tuple")
	reject(t, `struct P{x:i64};method P.len(self){1};fn f(p:P)->Bool requires{p.len()>0}{true}`, "Array or Tuple")
}

func TestContractTypes(t *testing.T) {
	const custom = "struct Box{x:i64};method Box.isSome(self){true};"
	checkType(t, custom+"fn f(x:Box)->Bool{x.isSome()};f(Box{x:0})", "Bool")
	reject(t, custom+"fn f(x:Box)->Bool requires{x.isSome()}{true}", "require an Option")
	reject(t, "fn f(x:Result<i64,i64>)->i64 ensures(r){r==x.unwrapOr(0)}{0}", "require an Option")
	reject(t, "fn f()->Bool requires{Option.isSome()}{true}", "require an Option")
	reject(t, "fn f(x:i64)->i64 ensures(r){r.isSome()}{x}", "require an Option")
	checkType(t, "fn f(x:i64)->Bool requires{x>0} ensures(r){r == (x>0)}{x>0};f(42)", "Bool")
	reject(t, "fn f(x:i64)->i64 requires{x}{x}", "Bool")
	reject(t, "fn f(x:i64)->i64 ensures(r){r}{x}", "Bool")
}
