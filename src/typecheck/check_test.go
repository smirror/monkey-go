package typecheck_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"strings"
	"testing"
)

func checkType(t *testing.T, source, want string) {
	t.Helper()
	result := engine.AnalyzeTypes("typed.mk", source)
	if len(result.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}
	if result.Next == nil {
		t.Fatal("no accepted type state")
	}
	if got := typecheck.Display(result.Type); got != want {
		t.Fatalf("type = %q, want %q", got, want)
	}
}

func reject(t *testing.T, source, message string) {
	t.Helper()
	result := engine.AnalyzeTypes("typed.mk", source)
	if result.Next != nil {
		t.Fatal("invalid source accepted")
	}
	for _, report := range result.Diagnostics {
		if strings.Contains(report.Message, message) {
			if report.Span.Source == nil || report.Span.Source.Name != "typed.mk" {
				t.Fatal("missing diagnostic source")
			}
			return
		}
	}
	t.Fatalf("expected %q, got %+v", message, result.Diagnostics)
}

func TestScalarInference(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let x = 42; x", "i64"},
		{"let mut x: i64 = 1; x += 2; x", "i64"},
		{"let x = 1; let x = \"text\"; x", "String"},
		{"1 + 2.0", "f64"},
		{"1 < 2.0", "Bool"},
		{"\"a\" + \"b\"", "String"},
		{"-2", "i64"},
		{"!false", "Bool"},
		{"if (true) { 1 }", "Unit"},
		{"let flag = false; if (flag) { 1 } else { \"s\" }", "Union[String,i64]"},
		{"let mut n = 0; for x in range(3) { n += x; } n", "i64"},
		{"outer: while true { for i in [1] { break outer; } }", "Unit"},
		{"return 42; ()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestScalarTypeErrors(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let x: i64 = \"s\"", "cannot assign String to i64"},
		{"let mut x = 1; x = \"s\"", "cannot assign String to i64"},
		{"let mut x = 1; x += 2.0", "cannot assign f64 to i64"},
		{"let x = 1; x = 2", "immutable binding"},
		{"1 + true", "operator + is not defined"},
		{"1 % 2.0", "operator % is not defined"},
		{"-true", "operator - is not defined"},
		{"let x: f128 = 1", "unknown or unsupported type"},
		{"let x: i64[String] = 1", "takes no type arguments"},
		{"let x: Array[i64, String] = []", "invalid type arguments"},
		{"for x in 1 {}", "cannot iterate"},
		{"let f = fn() -> i64 { return; }; f()", "cannot assign Unit to i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}

func TestCollectionAndTaggedTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1, 2, 3]", "Array[i64]"},
		{"[1, \"s\", true]", "Array[Union[Bool,String,i64]]"},
		{"let xs: Array[i64] = []; xs", "Array[i64]"},
		{"let mut xs = []; xs = xs.push(1); xs", "Array[i64]"},
		{"let x: Array[Option[i64]] = [none(), some(1)]; x", "Array[Option[i64]]"},
		{"{\"x\": 1, \"y\": 2}", "HashMap[String,i64]"},
		{"let h: HashMap[String, i64] = {}; h", "HashMap[String,i64]"},
		{"[1, 2][0]", "Union[None,i64]"},
		{"[1].get(0)", "Option[i64]"},
		{"\"日本\"[1]", "Union[None,String]"},
		{"[none()].get(0)", "Option[None]"},
		{"let x: Option[i64] = none(); x", "Option[i64]"},
		{"some(())", "Option[Unit]"},
		{"ok(1)", "Result[i64,Never]"},
		{"err(\"bad\")", "Result[Never,String]"},
		{"let r: Result[i64, String] = ok(42); r", "Result[i64,String]"},
		{"some(1).unwrapOr(\"fallback\")", "Union[String,i64]"},
		{"err(\"bad\").errorValue()", "Option[String]"},
		{"[1].push(\"s\")", "Array[Union[String,i64]]"},
		{"[1].first()", "Option[i64]"},
		{"[1].last()", "Option[i64]"},
		{"[1].rest()", "Array[i64]"},
		{"[1].reverse()", "Array[i64]"},
		{"{\"a\": 1}.keys()", "Array[String]"},
		{"{\"a\": 1}.values()", "Array[i64]"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestCollectionTypeErrors(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let xs: Array[i64] = [\"s\"]", "cannot assign String to i64"},
		{"let x = []", "cannot infer type"},
		{"let x = {}", "cannot infer type"},
		{"{1.0: 2}", "key type must be hashable"},
		{"let h: HashMap[f64, i64] = {}", "key type must be hashable"},
		{"let h = {}; h.get(1.0)", "cannot infer type"},
		{"[1][true]", "cannot assign Bool to i64"},
		{"{\"a\": 1}[1]", "cannot assign i64 to String"},
		{"[1][0] + 1", "operator + is not defined"},
		{"(1).isSome()", "isSome requires"},
		{"none().isOk()", "isOk requires"},
		{"(1).unwrapOr(2)", "unwrapOr requires"},
		{"(1).errorValue()", "errorValue requires"},
		{"(1).toArray()", "toArray requires"},
		{"[1].toMatrix()", "toMatrix requires"},
		{"(1).andThen(fn(x){x})", "andThen requires"},
		{"err(1).orElse(fn(x){x})", "orElse callback must return"},
		{"(1).get(2)", "cannot index"},
		{"[1].keys()", "requires HashMap"},
		{"(1).first()", "requires Array"},
		{"(1).len()", "requires Array, String, Tuple or HashMap"},
		{"let mut xs = [1]; xs = xs.push(\"s\")", "cannot assign String to i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
