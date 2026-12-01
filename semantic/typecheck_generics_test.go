package semantic_test

import (
	"monkey-go/ast"
	"monkey-go/semantic"
	"monkey-go/types"
	"strings"
	"testing"
)

func TestStaticGenericCalls(t *testing.T) {
	cases := []struct {
		source string
		want string
	}{
		{"let id = fn(x) { x }; id(1); id(\"text\")", "String"},
		{"let wrap = fn(x) { some(x) }; wrap(1)", "Option[i64]"},
		{"let pair = fn(x, y) { [x, y] }; pair(1, \"x\")", "Array[String | i64]"},
		{"let make = fn(x) { fn() { x } }; let f = make(1); f()", "i64"},
		{"let id = fn(x) { x }; let f: fn(i64) -> i64 = id; f(1)", "i64"},
		{"let id = fn(x) { x }; map([1, 2], id)", "Array[i64]"},
		{"let id = fn(x) { x }; let a: Array[i64] = id([]); a", "Array[i64]"},
		{"let id = fn(lazy x) { x }; id(1)", "i64"},
		{"let keep = fn(x) { let mut y = x; y = x; y }; keep(\"x\")", "String"},
		{"let id = fn(x) { x }; let wrap = fn(x) { some(id(x)) }; wrap(1)", "Option[i64]"},
		{"let id = fn(x) { x }; let f = fn(x) { [id(x), id(\"x\")] }; f(1)", "Array[String | i64]"},
		{"let id = fn(x) { x }; let f = fn(x) { map([x], id) }; f(true)", "Array[Bool]"},
		{"let id = fn(x) { x }; let f = fn(x) { id([x]) }; f(1)", "Array[i64]"},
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

func TestStaticGenericValueRestriction(t *testing.T) {
	cases := []struct {
		source string
		want string
	}{
		{"let mut id = fn(x) { x }; id(1)", "requires a type annotation"},
		{"let id = fn(x) { x }; let alias = id;", "requires a call or a concrete callable context"},
		{"let f = fn(x) { x + 1 }; f(1)", "requires a type annotation"},
		{"let mut n = 1; let set = fn(x) { n = x; }; set(\"x\")", "expected i64"},
		{"let f = fn(x) { f(x) }; f(1)", "type of f is unavailable"},
		{"let id = fn(x) { x }; let f = fn(x) { let y: i64 = id(x); y }; f(\"x\")", "expected i64"},
		{"let id = fn(x) { x }; let f: fn(i64) -> String = id;", "cannot instantiate"},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			result := checkSource(t, tc.source, nil)
			if result.Next != nil || len(result.Diagnostics) == 0 {
				t.Fatal("unsafe or unresolved polymorphism accepted")
			}
			for _, diagnostic := range result.Diagnostics {
				if strings.Contains(diagnostic.Message, tc.want) {
					return
				}
			}
			t.Fatalf("want %q, got %+v", tc.want, result.Diagnostics)
		})
	}
}

func TestStaticGenericSessionAndCallModes(t *testing.T) {
	definition := checked(t, "let id = fn(lazy x) { x };", nil)
	scheme, ok := definition.Next.LookupScheme("id")
	if !ok || definition.ResultScheme == nil || definition.ResultType != nil {
		t.Fatal("generalized declaration lost its explicit scheme")
	}
	if got := scheme.String(); got != "forall T1. fn(lazy T1) -> T1" {
		t.Fatal(got)
	}
	if _, ok := definition.Next.LookupType("id"); ok {
		t.Fatal("generic scheme leaked as a monomorphic binding")
	}
	result := checked(t, "id(1); id(\"x\")", definition.Next)
	first := result.Program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	second := result.Program.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if !types.Equal(result.Types[first], types.I64) || !types.Equal(result.Types[second], types.Text) {
		t.Fatal("generic calls contaminated each other's inferred types")
	}
	if modes := result.CallModes[first]; len(modes) != 1 || modes[0] != semantic.ByName {
		t.Fatalf("missing inferred lazy mode: %v", modes)
	}
	if !types.Concrete(result.Types[first.Function]) || !types.Concrete(result.Types[second.Function]) {
		t.Fatal("call-site signatures were not fully instantiated")
	}
	failed := checkSource(t, "let mut id = fn(x) { x };", definition.Next)
	if failed.Next != nil {
		t.Fatal("invalid shadowing published a state")
	}
	again := checked(t, "id(true)", definition.Next)
	if !types.Equal(again.ResultType, types.Bool) {
		t.Fatal("failed submission specialized the previous scheme")
	}
}
