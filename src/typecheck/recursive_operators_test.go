package typecheck_test

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
)

func TestRecursiveReturnDelayedOperators(t *testing.T) {
	for _, body := range []string{
		`-f()`, `~f()`, `f()<1`, `1>=f()`, `true && (f()<1)`, `false || (1>f())`,
		`let x:i64=f()+1;x`, `let x:i64=1+f();x`, `let x:i64=(f()+1)*2;x`,
		`let x:i64=-f();x`, `let x:Bool=f()<1;x`, `let x:i64=f()<1;x`, `let x:i64=f()==1;x`,
		`-(f()<1)`, `(f()<1)+1`, `let x:Bool=-(f()+1);x`,
		`f()+(f()<1)`, `(f()<1)+f()`, `f()+(1+(f()<1))`,
	} {
		t.Run(body, func(t *testing.T) {
			checkType(t, `fn f(){`+body+`};f()`, "Never")
			a := `fn f(){` + strings.ReplaceAll(body, "f()", "g()") + `};`
			const b = `fn g(){f()};`
			for _, decls := range []string{a + b, b + a} {
				checkType(t, decls+`f()`, "Never")
				checkType(t, decls+`g()`, "Never")
			}
		})
	}
	checkType(t, `fn f(){f()+(if true{return 1}else{f()})};f()`, "Never")
	checkType(t, `fn f(n:i64){if n==0{1}else{let x:i64=f(n-1)+1;x}};f(1)+1`, "i64")
	checkType(t, `fn f(n:i64){if n==0{1}else{-f(n-1)}};f(1)`, "i64")
	reject(t, `fn f(){f()<true};f()`, "operator < is not defined for Bool")
	reject(t, `fn f(n:i64){if n==0{true}else{-f(n-1)}};f(1)`, "operator - is not defined for Bool")
	reject(t, `fn f(n:i64){if n==0{1}else{let x:Bool=f(n-1)+1;1}};f(1)`, "cannot assign i64 to Bool")
}

func TestRecursiveReturnFailedOverloads(t *testing.T) {
	for _, source := range []string{`fn f(){[-f()]}`, `fn f(){[~f()]}`, `fn f(){[-g()]};fn g(){f()}`, `fn g(){f()};fn f(){[-g()]}`} {
		r := engine.AnalyzeTypes("growth.mk", source)
		if r.Next != nil || len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, "growing recursive type") {
			t.Errorf("%s: expected just the growth error, got %+v", source, r.Diagnostics)
		}
	}
}

func TestRecursiveReturnIndependentOverload(t *testing.T) {
	r := engine.AnalyzeTypes("independent.mk", `fn f(x){-x;[-f(x)]}`)
	if len(r.Diagnostics) != 2 || !strings.Contains(r.Diagnostics[0].Message, "growing recursive type") ||
		!strings.Contains(r.Diagnostics[1].Message, "cannot infer operand types for -") {
		t.Fatalf("want growth and independent ambiguous operand, got %+v", r.Diagnostics)
	}
}

func TestRecursiveReturnGenericEquality(t *testing.T) {
	for _, expr := range []string{"spin()==x", "x==spin()", "spin()!=x", "x!=spin()"} {
		decls := `fn spin(){spin()};fn eq(x){` + expr + `};`
		checkType(t, decls+`eq(1);eq(true)`, "Never")
		checkType(t, decls+`eq(true);eq(1)`, "Never")
	}
	checkBoolAdditionError(t, `fn spin(){spin()};fn add(x){spin()+x};add(true)`)
	checkBoolAdditionError(t, `fn f(){-(f()+true)};f()`)
	checkBoolAdditionError(t, `fn f(){let x:i64=(f()+1)+true;x};f()`)
}

func TestRecursiveReturnIndependentUnitResult(t *testing.T) {
	for _, mode := range []string{"", "lazy "} {
		source := `fn take(` + mode + `x:Bool){0};take(if true{let bad:i64="s"})`
		r := engine.AnalyzeTypes("unit.mk", source)
		if r.Next != nil || len(r.Diagnostics) != 2 ||
			r.Diagnostics[0].Message != "cannot assign String to i64" ||
			r.Diagnostics[1].Message != "cannot assign Unit to Bool" ||
			r.Diagnostics[1].Span.Start.Offset != strings.Index(source, "if true") {
			t.Errorf("%s: expected an initializer error and an independent Unit mismatch, got %+v", source, r.Diagnostics)
		}
	}
}

func TestRecursiveReturnCallDiagnosticSites(t *testing.T) {
	for _, source := range []string{
		`fn foo(n:i64)->i64{1};false && foo("bad")`,
		`fn foo(n:i64)->i64{1};fn take(lazy x:Bool){0};take(foo("bad"))`,
		`fn foo(n:i64){1};true || foo("bad")`,
		`fn foo(n:i64){false && foo("bad");1};foo(0)`,
		`fn foo(n:i64){true || foo("bad");1};foo(0)`,
		`fn foo(n:i64){false && bar("bad");1};fn bar(n:i64){foo(n)};foo(0)`,
		`fn bar(n:i64){foo(n)};fn foo(n:i64){false && bar("bad");1};foo(0)`,
	} {
		arg := strings.Index(source, `"bad"`)
		want := map[int]string{
			arg: "cannot assign String to i64",
			strings.LastIndexAny(source[:arg-1], " (") + 1: "cannot assign i64 to Bool",
		}
		r := engine.AnalyzeTypes("call.mk", source)
		if r.Next != nil || len(r.Diagnostics) != len(want) {
			t.Errorf("%s: want %v, got %+v", source, want, r.Diagnostics)
			continue
		}
		for _, d := range r.Diagnostics {
			if d.Span.Source == nil || want[d.Span.Start.Offset] != d.Message {
				t.Errorf("%s: unexpected or duplicate diagnostic: %+v", source, d)
			}
			delete(want, d.Span.Start.Offset)
		}
	}
}
