package typecheck_test

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

func checkHoles(t *testing.T, source string, want ...string) *typecheck.Result {
	t.Helper()
	r := engine.AnalyzeTypes("holes.mk", source)
	if r.Next != nil || len(r.Holes) != len(want) || len(r.Diagnostics) != len(want) {
		t.Fatalf("%s: want %d holes, got %d and diagnostics %+v", source, len(want), len(r.Holes), r.Diagnostics)
	}
	for i, h := range r.Holes {
		d := r.Diagnostics[i]
		if d.Span.Source == nil || d.Span != h.Span || source[h.Span.Start.Offset:h.Span.End.Offset] != "?"+h.Name ||
			!strings.HasPrefix(d.Message, "typed hole ?"+h.Name+": "+want[i]+"; in scope: ") {
			t.Errorf("hole %d: got %+v, expected %s", i, d, want[i])
		}
	}
	return r
}

func TestTypedHoleRigidType(t *testing.T) {
	r := checkHoles(t, `fn id<T>(x: T) -> T { ?body }`, "expected T")
	h := r.Holes[0]
	if h.Expected.Kind() != types.Variable || h.Expected.VariableName() != "T" {
		t.Fatalf("expected rigid T, got %v", h.Expected)
	}
	for _, b := range h.Scope {
		if b.Name == "x" && b.ID != 0 && b.Type.ID() == h.Expected.ID() {
			return
		}
	}
	t.Fatalf("x should have the same T as the result: %+v", h)
}

func TestTypedHoleContext(t *testing.T) {
	checkHoles(t, `fn f(x:Bool)->i64{if x{?yes}else{?no}}`, "expected i64", "expected i64")
	checkHoles(t, `fn f()->Bool{return ?value}`, "expected Bool")
	checkHoles(t, `fn f()->i64{if ?cond{1}else{?other}}`, "expected Bool", "expected i64")
	checkHoles(t, `fn take(x:String){0};take(?arg)`, "expected String")
	checkHoles(t, `let a:i64=?same;let b:Bool=?same`, "expected i64", "expected Bool")
	checkHoles(t, `let value=?later;let n:i64=value`, "expected i64")
	checkHoles(t, `let sum:i64=1+?delta`, "expected i64")
	checkHoles(t, `const n:i64=?init;let y:i64=n`, "expected i64")
	checkHoles(t, `fn f<T>(x:T)->Array<T>{?items}`, "expected Array<T>")
	checkHoles(t, `fn f(n:i64)->i64{if n==0{return ?base};?step}`, "expected i64", "expected i64")
	checkHoles(t, `let f:fn(i64)->String=?render`, "expected fn(i64)->String")
	checkHoles(t, `let a:Array<i64>=[?item]`, "expected i64")
	r := checkHoles(t, `?unknown`, "cannot infer expected type")
	if r.Holes[0].Expected != nil || len(r.Holes[0].Scope) != 0 {
		t.Fatal(r.Holes)
	}
}

func TestTypedHoleForwardBinding(t *testing.T) {
	r := checkHoles(t, `fn f()->i64{?body};fn g(x:Bool){1}`, "expected i64")
	if !strings.Contains(r.Diagnostics[0].Message, "g: fn(Bool)->i64") {
		t.Fatal(r.Diagnostics)
	}
}

func TestTypedHoleScopeAndFlow(t *testing.T) {
	const source = `let outer=1;fn choose(x:i64 | None)->i64{if x!=none(){let outer="shadow";?yes}else{?no}};let later=true`
	r := checkHoles(t, source, "expected i64", "expected i64")
	for i, want := range []string{"outer: String, x: i64", "outer: i64, x: None"} {
		msg := r.Diagnostics[i].Message
		if !strings.Contains(msg, want) || strings.Contains(msg, "later:") || strings.Count(msg, "outer:") != 1 {
			t.Errorf("hole %d: %s", i, msg)
		}
	}
}

func TestTypedHoleFailedCallStillReportsArgument(t *testing.T) {
	r := engine.AnalyzeTypes("arity.mk", `fn zero(){0};zero(?extra)`)
	if r.Next != nil || len(r.Diagnostics) != 2 || len(r.Holes) != 1 || r.Holes[0].Expected != nil ||
		!strings.Contains(r.Diagnostics[0].Message, "wrong number of arguments") ||
		!strings.Contains(r.Diagnostics[1].Message, "typed hole ?extra: cannot infer expected type") {
		t.Fatal(r.Diagnostics)
	}
}

func TestTypedHoleRepeatedSplice(t *testing.T) {
	const source = `macro pair(x) quote { [unquote(x), unquote(x)] }; pair(?first); ?second`
	r := checkHoles(t, source, "cannot infer expected type", "cannot infer expected type")
	if r.Holes[0].Name != "first" || r.Holes[1].Name != "second" {
		t.Fatal(r.Holes)
	}
}

func TestTypedHoleIndependentErrorsAndRollback(t *testing.T) {
	s := engine.NewTypeSession()
	if r := s.Analyze("good.mk", `let stable=1`); r.Next == nil {
		t.Fatal(r.Diagnostics)
	}
	r := s.Analyze("bad.mk", `let bad:Bool=1;let fresh:i64=?a;let problem:i64="x";let flag:Bool=?b`)
	if r.Next != nil || len(r.Diagnostics) != 4 || len(r.Holes) != 2 {
		t.Fatalf("missing independent errors: %+v", r.Diagnostics)
	}
	for i, want := range []string{"cannot assign i64 to Bool", "cannot assign String to i64", "typed hole ?a: expected i64", "typed hole ?b: expected Bool"} {
		if !strings.HasPrefix(r.Diagnostics[i].Message, want) {
			t.Errorf("diagnostic %d: %+v", i, r.Diagnostics[i])
		}
	}
	if r := s.Analyze("next.mk", `stable+1`); r.Next == nil {
		t.Fatal(r.Diagnostics)
	}
	if r := s.Analyze("next.mk", `fresh`); r.Next != nil || len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, "identifier not found") {
		t.Fatalf("hole submission leaked: %+v", r.Diagnostics)
	}
}
