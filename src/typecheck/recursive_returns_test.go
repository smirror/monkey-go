package typecheck_test

import (
	"fmt"
	"strings"
	"testing"

	"monkey-go/src/engine"
)

func TestRecursiveReturns(t *testing.T) {
	for _, tc := range []struct{ first, second, expr, want string }{
		{`fn even(n:i64){if n==0{true}else{odd(n-1)}}`, `fn odd(n:i64){if n==0{false}else{even(n-1)}}`, `even(42)`, "Bool"},
		{`fn even(n:i64)->Bool{if n==0{true}else{odd(n-1)}}`, `fn odd(n:i64){if n==0{false}else{even(n-1)}}`, `odd(7)`, "Bool"},
		{`fn a(n:i64){if n==0{return 1};b(n-1)}`, `fn b(n:i64){if n==0{return "x"};a(n-1)}`, `a(2)`, "Union<String,i64>"},
		{`fn a(n:i64){if n==0{return 1};b(n-1)}`, `fn b(n:i64){a(n-1)}`, `b(1)`, "i64"},
		{`fn a(){b()}`, `fn b(){a()}`, `a()`, "Never"},
		{`fn a(n:i64){if n>0{b(n-1)};1}`, `fn b(n:i64){if n>0{a(n-1)};true}`, `(a(2),b(2))`, "Tuple<i64,Bool>"},
		{`fn use(){identity(42)}`, `fn identity(x){x}`, `(use(),identity(true))`, "Tuple<i64,Bool>"},
	} {
		checkType(t, tc.first+";"+tc.second+";"+tc.expr, tc.want)
		checkType(t, tc.second+";"+tc.first+";"+tc.expr, tc.want)
	}
	checkType(t, `fn down(n:i64){if n==0{0}else{down(n-1)}};down(3)`, "i64")
	checkType(t, `fn spin(){spin()};spin()`, "Never")
	checkType(t, `fn f(n:i64){if n==0{return 1};return f(n-1);return "dead"};f(3)`, "i64")
	checkType(t, returnRing(64, true), "i64")
}

func TestRecursiveReturnConstraints(t *testing.T) {
	const nested = `fn f(x,n:i64){if n==0{x}else{f(f(x,n-1),n-1)}};`
	const captured = `fn outer(x){let mut v=x;fn f(n:i64){if n==0{v}else{v=f(n-1);v}};f(1)};`
	const closed = `fn f(n:i64){f(f(n))};`
	for _, tc := range []struct{ name, source, want, failure string }{
		{"nested/input", nested + `f(42,1)`, "i64", ""},
		{"nested/other", nested + `f("base",1)`, "String", ""},
		{"nested/conflict", nested + `let b:Bool=f(42,1)`, "", "cannot assign i64 to Bool"},
		{"nested/unknown", nested + `f([],1)`, "", "cannot infer"},
		{"nested/downstream", nested + `f(42,1)+1`, "i64", ""},
		{"capture/input", captured + `outer(42)`, "i64", ""},
		{"capture/other", captured + `outer("ok")`, "String", ""},
		{"capture/conflict", captured + `let b:Bool=outer(42)`, "", "cannot assign i64 to Bool"},
		{"capture/unknown", captured + `outer([])`, "", "cannot infer"},
		{"capture/downstream", captured + `outer(42)+1`, "i64", ""},
		{"closed/typed", closed + `f(42)`, "Never", ""},
		{"closed/after-call", `fn f(n:i64){f(n);42};f(42)`, "Never", ""},
		{"closed/initializer", `fn f(n:i64){let x:i64=f(n);x};f(42)`, "Never", ""},
		{"closed/operator", `fn f(n:i64){f(n)+1};f(42)`, "Never", ""},
		{"closed/right", `fn f(n:i64){1+f(n-1)};f(42)`, "Never", ""},
		{"closed/mutual-tail", `fn f(n:i64){g(n-1);42};fn g(n:i64){f(n)};g(1)`, "Never", ""},
		{"closed/dead-type-error", `fn f(n:i64){f(n);let b:Bool=1};f(42)`, "", "cannot assign i64 to Bool"},
		{"open/explicit-exit", `fn f(n:i64){if n==0{return 1};f(n-1);true};f(2)`, "Union<Bool,i64>", ""},
		{"open/by-name", `fn skip(lazy n:i64){42};fn f(){skip(f())};f()`, "i64", ""},
		{"closed/unknown", `fn f(n){f(f(n))};f(42)`, "Never", ""},
		{"closed/conflict", closed + `f("bad")`, "", "cannot assign String to i64"},
		{"closed/downstream", closed + `fn g(x:i64){x};f(42)(g("bad"))`, "", "cannot assign String to i64"},
		{"mutual/closed", `fn f(n:i64){g(g(n))};fn g(n:i64){f(n)};f(42)`, "Never", ""},
		{"base/conflict", `fn f(n:i64){if n==0{true}else{f(f(n-1))}};f(1)`, "", "cannot assign Bool to i64"},
		{"base/conditional-conflict", `fn f(n:i64){if n==0{true}else{f(if true{f(n-1)}else{n})}};f(1)`, "", "cannot assign Bool to i64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.failure == "" {
				checkType(t, tc.source, tc.want)
				return
			}
			r := engine.AnalyzeTypes("uses.mk", tc.source)
			if r.Next != nil || len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, tc.failure) {
				t.Fatalf("expected one %q diagnostic, got %+v", tc.failure, r.Diagnostics)
			}
		})
	}
}

func TestRecursiveReturnSizeLimit(t *testing.T) {
	var src strings.Builder
	for i := range 16 {
		fmt.Fprintf(&src, "fn grow%d(){(grow%d(),grow%d())};", i, i+1, i+1)
	}
	// This call closes the capture cycle but doesn't contribute to the result.
	src.WriteString(`fn grow16(){if false{grow0()};0}`)
	reject(t, src.String(), "recursive return type too large")
}

func TestRecursiveReturnErrors(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{`fn f()->Bool{g()};fn g(){if true{1}else{f()}}`, "cannot assign"},
		{`fn g(){if true{1}else{f()}};fn f()->Bool{g()}`, "cannot assign"},
		{`fn f()->Bool{if true{1}else{g()}};fn g(){f()}`, "cannot assign"},
		{`fn nest(n:i64){if n==0{0}else{[nest(n-1)]}}`, "growing recursive type in nest"},
		{`fn a(){[b()]};fn b(){a()}`, "growing recursive type in a"},
		{`fn b(){a()};fn a(){[b()]}`, "growing recursive type in a"},
		{`fn a(){b()};fn b(){a() + true}`, "operator + is not defined for Bool"},
		{`fn f<T>(x:T)->T{f<i64>(1)}`, "recursive calls must preserve"},
		{`fn a(x){b([x])};fn b(x){a(x)}`, "cannot assign"},
		{`fn a(n:i64){b("wrong")};fn b(n:i64){a(n)}`, "cannot assign"},
		{`fn spin(){spin()};fn g(x:i64){x};spin()(g("bad"))`, "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};spin().map(g("bad"))`, "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};spin()[0,g("bad")]`, "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};spin()[:g("bad")]`, "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};[1][spin():g("bad")]`, "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};[[1]][spin(),g("bad")]`, "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};[1;2][spin(),g("bad")]`, "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};Tensor.zeros<i64>([2,2])[spin(),g("bad")]`, "cannot assign String to i64"},
		{`fn a(){b()};let x=1;fn b(){a()}`, "identifier not found: b"},
	} {
		r := engine.AnalyzeTypes("recursive.mk", tc.source)
		if r.Next != nil || len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, tc.message) || r.Diagnostics[0].Span.Source == nil {
			t.Errorf("%s: expected one %q diagnostic, got %+v", tc.source, tc.message, r.Diagnostics)
		}
	}
}
