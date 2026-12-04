package typecheck_test

import "testing"

func TestTupleTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"(1, true)", "Tuple[i64,Bool]"},
		{"(1,)", "Tuple[i64]"},
		{"()", "Unit"},
		{"(1)", "i64"},
		{"((1,), true)", "Tuple[Tuple[i64],Bool]"},
		{"let t: Tuple[f64, Option[i64]] = (1, none()); t", "Tuple[f64,Option[i64]]"},
		{"let t: Tuple[Array[i64], String] = ([], \"x\"); t", "Tuple[Array[i64],String]"},
		{"let f = fn[T](x: T) -> Tuple[T,Bool] { (x,true) }; f(42)", "Tuple[i64,Bool]"},
		{"let t = (1,\"x\"); t[0] + 2", "i64"},
		{"(1,\"x\")[-1]", "String"},
		{"(1,\"x\")[2]", "None"},
		{"(1,\"x\")[-3]", "None"},
		{"let i = 1; (1,\"x\")[i]", "Union[None,String,i64]"},
		{"(1,\"x\").get(1)", "Option[String]"},
		{"(1,).get(9)", "Option[Never]"},
		{"let i = 0; (1,\"x\").get(i)", "Option[Union[String,i64]]"},
		{"(none(),).get(0)", "Option[None]"},
		{"(1,true).len()", "i64"},
		{"(1, true) == (1.0, true)", "Bool"},
		{"let f = fn() -> Tuple[i64,String] { return (1,\"x\"); }; f()", "Tuple[i64,String]"},
		{"let f = fn() -> i64 { (1, if (true) { return 42; }, 2) }; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestTupleTypeRejections(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let t: Tuple[i64,String] = (1,); t", "Tuple has 1 elements"},
		{"let t: Tuple[i64,String] = (1,true); t", "cannot assign Bool to String"},
		{"let t = (1,\"x\"); let u: Tuple[f64,String] = t; u", "cannot assign Tuple"},
		{"let t: Tuple = (1,); t", "invalid type arguments"},
		{"(1, true)[false]", "cannot assign Bool to i64"},
		{"(1,).get(\"x\")", "cannot assign String to i64"},
		{"let i = 0; (1,true)[i] + 1", "operator + is not defined"},
		{"{(1,2): 3}", "must be hashable"},
		{"(1,).push(2)", "requires Array"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
