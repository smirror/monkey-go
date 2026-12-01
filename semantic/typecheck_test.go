package semantic_test

import (
	"monkey-go/ast"
	"monkey-go/evaluator"
	"monkey-go/lexer"
	"monkey-go/object"
	"monkey-go/parser"
	"monkey-go/semantic"
	"monkey-go/types"
	"strings"
	"testing"
)

func checkSource(t *testing.T, source string, state *semantic.State) *semantic.Analysis {
	t.Helper()
	p := parser.New(lexer.NewWithFilename("types.mk", source))
	program := p.ParseProgram()
	if len(p.Diagnostics()) != 0 {
		t.Fatalf("parse diagnostics: %+v", p.Diagnostics())
	}
	macros := object.NewEnvironment()
	evaluator.DefineMacros(program, macros)
	expanded, err := evaluator.ExpandMacros(program, macros)
	if err != nil {
		t.Fatal(err)
	}
	if state == nil {
		state = semantic.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
	}
	return semantic.Check(expanded.(*ast.Program), state)
}

func checked(t *testing.T, source string, state *semantic.State) *semantic.Analysis {
	t.Helper()
	analysis := checkSource(t, source, state)
	if len(analysis.Diagnostics) != 0 || analysis.Next == nil {
		t.Fatalf("unexpected type diagnostics for %q: %+v", source, analysis.Diagnostics)
	}
	return analysis
}

func TestStaticInference(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{"42", "i64"},
		{"1.5 + 2", "f64"},
		{"true && !false", "Bool"},
		{"let mut x: i64 = 1; x += 2; x", "i64"},
		{"let x = 1; let x = \"x\"; x", "String"},
		{"let x: f64 = 42; x", "f64"},
		{"let x: f64 = -42; x", "f64"},
		{"if (true) { 1 } else { \"x\" }", "String | i64"},
		{"if (true) { 1 }", "Unit"},
		{"let mut total = 0; for x in [1, 2] { total += x; } total", "i64"},
		{"let mut x = 0; while (x < 2) { x += 1; } x", "i64"},
		{"for x in range(3) { if (x == 1) { break; } }", "Unit"},
		{"let f = fn(x: i64) -> i64 { x + 1 }; f(2)", "i64"},
		{"let f = fn(x: i64) { x == 1 }; f(2)", "Bool"},
		{"let f: fn(i64) -> i64 = fn(x) { x }; f(2)", "i64"},
		{"let f = fn(n: i64) -> i64 { if (n == 0) { 1 } else { n * f(n - 1) } }; f(3)", "i64"},
		{"let f = fn(x: i64) -> i64 { if (x > 0) { return x; } else { return 0; }; \"unreachable\" }; f(1)", "i64"},
		{"let mut n = 0; let f = fn() { n += 1 }; f()", "i64"},
		{"let mut even: fn(i64) -> Bool = fn(n) { false }; let odd = fn(n: i64) -> Bool { if (n == 0) { false } else { even(n - 1) } }; even = fn(n: i64) -> Bool { if (n == 0) { true } else { odd(n - 1) } }; even(4)", "Bool"},
		{"let f = fn(lazy x: i64) -> i64 { 0 }; f(1 / 0)", "i64"},
		{"let f = fn(lazy x: i64) -> i64 { x }; f(if (true) { return 1; } else { 2 })", "i64"},
		{"let m = macro(x) { x; }; m(1 + 2)", "i64"},
		{"read_file(\"not-opened\")", "Result[String, String]"},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			result := checked(t, tc.source, nil)
			if got := types.SourceString(result.ResultType); got != tc.want {
				t.Fatalf("type %s, want %s", got, tc.want)
			}
		})
	}
}

func TestStaticCollections(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{"[1, \"x\"]", "Array[String | i64]"},
		{"let a: Array[i64] = []; a", "Array[i64]"},
		{"let a: Array[Option[i64]] = [some(1), none()]; a", "Array[Option[i64]]"},
		{"let a: Array[Array[i64]] = [[], [1]]; a", "Array[Array[i64]]"},
		{"[1][0]", "None | i64"},
		{"let a: Array[Never] = []; a[0]", "None"},
		{"get([1], 0)", "Option[i64]"},
		{"get([none()], 0)", "Option[None]"},
		{"get(\"日本\", 0)", "Option[String]"},
		{"\"abc\"[-1]", "None | String"},
		{"let h: HashMap[String, i64] = {}; get(h, \"a\")", "Option[i64]"},
		{"{1: \"x\", \"k\": \"y\"}", "HashMap[String | i64, String]"},
		{"some(())", "Option[Unit]"},
		{"some(none())", "Option[None]"},
		{"none()", "None"},
		{"let r: Result[i64, String] = ok(2); r", "Result[i64, String]"},
		{"err(\"failure\")", "Result[Never, String]"},
		{"unwrap_or(get([1], 0), \"x\")", "String | i64"},
		{"unwrap_or(none(), 2)", "i64"},
		{"first([1, 2])", "Option[i64]"},
		{"push([], 1)", "Array[i64]"},
		{"push([1], \"x\")", "Array[String | i64]"},
		{"let a: Array[Option[i64]] = [some(1)]; push(a, none())", "Array[Option[i64]]"},
		{"map([1, 2], fn(x) { x * 2 })", "Array[i64]"},
		{"filter([1, 2], fn(x) { x > 1 })", "Array[i64]"},
		{"sort([1, 2.0])", "Array[f64 | i64]"},
		{"sort([1, 2], fn(a, b) { a < b })", "Array[i64]"},
		{"let r: Result[i64, String] = ok(1); and_then(r, fn(x) { ok(x + 1) })", "Result[i64, String]"},
		{"let r: Result[i64, String] = err(\"x\"); or_else(r, fn(e) { ok(len(e)) })", "Result[i64, Never]"},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			result := checked(t, tc.source, nil)
			if got := types.SourceString(result.ResultType); got != tc.want {
				t.Fatalf("type %s, want %s", got, tc.want)
			}
		})
	}
}

func TestStaticDiagnostics(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{"let x: i64 = \"x\";", "expected i64"},
		{"let mut x = 1; x = \"x\";", "expected i64"},
		{"let mut x = 1; x += 0.5;", "expected i64"},
		{"let x = 1; x = 2;", "immutable"},
		{"1 + \"x\"", "operator +"},
		{"if (1) { 2 }", "expected Bool"},
		{"!none()", "expected Bool"},
		{"true && 1", "expected Bool"},
		{"while (1) { break; }", "expected Bool"},
		{"for x in 1 { x }", "not iterable"},
		{"let x: f64 = 9007199254740993;", "not exactly representable"},
		{"let x: i32 = 1;", "unsupported type i32"},
		{"let x = 1; let y: f64 = x;", "expected f64"},
		{"let a: Option[i64, String] = none();", "expects 1 type arguments"},
		{"[]", "empty Array"},
		{"let h = {};", "empty HashMap"},
		{"let h: HashMap[f64, String] = {};", "not hashable"},
		{"{1.0: 2}", "not hashable"},
		{"let a: Array[i64] = [\"x\"];", "expected i64"},
		{"let a: Array[i64] = [1]; let b: Array[i64 | String] = a;", "expected Array"},
		{"[1][0] + 2", "operator +"},
		{"get([1], 0) + 2", "operator +"},
		{"get([1], \"x\")", "expected i64"},
		{"is_some([1][0])", "does not accept"},
		{"let f = fn(x: i64) -> i64 { if (x > 0) { return x; } }; f(1)", "expected i64, got Unit"},
		{"let f = fn(x: i64) { x }; f(\"x\")", "expected i64"},
		{"let f = fn(x: i64) { x }; f()", "expected 1 arguments"},
		{"let f = fn(x, y) { x + y }; f(1, 2)", "requires a type annotation"},
		{"filter([1], fn(x) { x })", "expected Bool"},
		{"sort([1, \"x\"])", "requires all numbers"},
		{"and_then(ok(1), fn(x) { x })", "must return Result"},
		{"import(\"unknown.mk\")", "not implemented"},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			result := checkSource(t, tc.source, nil)
			if result.Next != nil || len(result.Diagnostics) == 0 {
				t.Fatalf("expected diagnostic and no Next: %+v", result)
			}
			found := false
			for _, d := range result.Diagnostics {
				if strings.Contains(d.Message, tc.want) && d.Span.Start.Line > 0 && d.Span.Source != nil && d.Span.Source.Name == "types.mk" {
					found = true
				}
			}
			if !found {
				t.Fatalf("want source-located %q, got %+v", tc.want, result.Diagnostics)
			}
		})
	}
}

func TestStaticOperationAndBindingState(t *testing.T) {
	first := checked(t, "let mut x: f64 = 1; x + 2", nil)
	decl := first.Program.Statements[0].(*ast.LetStatement)
	if !types.Equal(first.Types[decl.Value], types.F64) {
		t.Fatal("contextual literal type was not recorded")
	}
	expr := first.Program.Statements[1].(*ast.ExpressionStatement).Expression
	op := first.Operations[expr]
	if !types.Equal(op.Result, types.F64) || op.Evaluation != types.PromoteRightToFloat {
		t.Fatalf("incorrect lowering operation: %+v", op)
	}
	oldBinding, _ := first.Next.Lookup("x")
	if typ, ok := first.Next.LookupType("x"); !ok || !types.Equal(typ, types.F64) {
		t.Fatalf("missing typed session binding: %v", typ)
	}
	failed := checkSource(t, "x = \"x\";", first.Next)
	if failed.Next != nil {
		t.Fatal("failed submission published a new state")
	}
	second := checked(t, "x += 1.0; let x = \"shadow\"; x", first.Next)
	newBinding, _ := second.Next.Lookup("x")
	if oldBinding.ID == newBinding.ID || !types.Equal(second.BindingTypes[oldBinding.ID], types.F64) {
		t.Fatal("shadowing corrupted the previous binding")
	}
	if typ, _ := first.Next.LookupType("x"); !types.Equal(typ, types.F64) {
		t.Fatal("accepted state was mutated")
	}
	if typ, _ := second.Next.LookupType("x"); !types.Equal(typ, types.Text) {
		t.Fatal("new binding has incorrect type")
	}
}
