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
	checkType(t, `fn f(x,n:i64){if n==0{x}else{f(f(x,n-1),n-1)}};f(42,1)`, "i64")
	checkType(t, `fn f(x,n:i64){if n==0{x}else{f(f(x,n-1),n-1)}};f("base",1)`, "String")
	checkType(t, `fn f(n:i64){if n==0{return 1};return f(n-1);return "dead"};f(3)`, "i64")
	checkType(t, returnRing(64, true), "i64")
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
		{`fn a(){b()};fn b(){a() + true}`, "cannot infer operand types"},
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
