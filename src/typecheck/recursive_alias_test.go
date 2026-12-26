package typecheck_test

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
)

func TestRecursiveReturnDiagnosticSites(t *testing.T) {
	const prefix = `fn take(x:Bool){0};fn f(n:i64){if n==0{1}else{take(`
	const suffix = `)}};f(2)`
	for _, tc := range []struct {
		name, arg string
		sites     []string
	}{
		{"siblings", `if n==1{f(0)}else{f(n-1)}`, []string{"f(0)", "f(n-1)"}},
		{"left", `if n==1{f(0)}else{true}`, []string{"f(0)"}},
		{"right", `if n==1{true}else{f(n-1)}`, []string{"f(n-1)"}},
		{"identical", `if n==1{f(0)}else{f(0)}`, []string{"f(0)", "f(0)"}},
		{"nested", `if n==1{f(0)}else{if n==2{f(1)}else{f(n-1)}}`, []string{"f(0)", "f(1)", "f(n-1)"}},
		{"match", `match n {1=>f(0),2=>f(1),_=>f(n-1)}`, []string{"f(0)", "f(1)", "f(n-1)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := prefix + tc.arg + suffix
			r := engine.AnalyzeTypes("sites.mk", source)
			if r.Next != nil || len(r.Diagnostics) != len(tc.sites) {
				t.Fatalf("want one diagnostic per %v; got %+v", tc.sites, r.Diagnostics)
			}
			want := make(map[int]bool)
			offset := len(prefix)
			for _, site := range tc.sites {
				start := strings.Index(source[offset:], site)
				if start < 0 {
					t.Fatalf("missing test site %q", site)
				}
				want[offset+start] = true
				offset += start + len(site)
			}
			for _, d := range r.Diagnostics {
				if d.Message != "cannot assign i64 to Bool" || d.Span.Source == nil || !want[d.Span.Start.Offset] {
					t.Errorf("unexpected or duplicate diagnostic: %+v", d)
				}
				delete(want, d.Span.Start.Offset)
			}
		})
	}
}

func TestRecursiveReturnIndependentSites(t *testing.T) {
	const prefix = `fn take(x:Bool){0};`
	const a = `fn a(n:i64){if n==0{1}else{take(b(take(a(0))))}};`
	for _, tc := range []struct{ name, result, outer string }{
		{"different", `"s"`, "cannot assign String to Bool"},
		{"same", `1`, "cannot assign i64 to Bool"},
		{"valid-outer", `true`, ""},
	} {
		b := `fn b(n:i64){if n>0{a(n-1)};` + tc.result + `};`
		for order, decls := range []string{a + b, b + a} {
			t.Run(tc.name+[]string{"/forward", "/reverse"}[order], func(t *testing.T) {
				source := prefix + decls + `a(1)`
				want := map[int]string{strings.Index(source, "a(0)"): "cannot assign i64 to Bool"}
				if tc.outer != "" {
					want[strings.Index(source, "b(take(")] = tc.outer
				}
				r := engine.AnalyzeTypes("nested.mk", source)
				if r.Next != nil || len(r.Diagnostics) != len(want) {
					t.Fatalf("want %v; got %+v", want, r.Diagnostics)
				}
				for _, d := range r.Diagnostics {
					if d.Span.Source == nil || want[d.Span.Start.Offset] != d.Message {
						t.Fatalf("unexpected diagnostic: %+v", d)
					}
					delete(want, d.Span.Start.Offset)
				}
			})
		}
	}
}

func TestRecursiveReturnLocalDiagnostics(t *testing.T) {
	const prefix = `fn f(n:i64){fn inner(m:i64)->Bool{`
	const suffix = `};if n==0{1}else{f(n-1)}};f(1)`
	for _, tc := range []struct {
		name, body string
		sites      []string
	}{
		{"siblings", `if m==0{f(0)}else{f(1)}`, []string{"f(0)", "f(1)"}},
		{"mixed", `if m==0{true}else{f(1)}`, []string{"f(1)"}},
		{"match", `match m {0=>f(0),_=>f(1)}`, []string{"f(0)", "f(1)"}},
		{"early", `if m==0{return f(0)};f(1)`, []string{"f(0)", "f(1)"}},
		{"let", `let x=f(0)`, []string{"let x="}},
		{"valid", `if m==0{true}else{false}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := prefix + tc.body + suffix
			if len(tc.sites) == 0 {
				checkType(t, source, "i64")
				return
			}
			r := engine.AnalyzeTypes("inner.mk", source)
			if r.Next != nil || len(r.Diagnostics) != len(tc.sites) {
				t.Fatalf("want one error per %v; got %+v", tc.sites, r.Diagnostics)
			}
			for i, site := range tc.sites {
				d := r.Diagnostics[i]
				if d.Message != "cannot assign i64 to Bool" || d.Span.Source == nil || d.Span.Start.Offset != strings.Index(source, site) {
					t.Errorf("want mismatch at %s; got %+v", site, d)
				}
			}
		})
	}
}

func TestRecursiveReturnAliases(t *testing.T) {
	const a = `fn a(n:i64){if n==0{return 1};if n==1{b(n)};let again=b;again(n);true};`
	const b = `fn b(n:i64){b(n);a(n)};`
	const branch = `fn a(n:i64){if n==0{return 1};if n==1{b(n)};let again=if n==2{b}else{b};again(n);true};`
	const productAlias = `fn a(n:i64){if n==0{return 1};let again=(b,0)[0];again(n);true};`
	for _, tc := range []struct{ name, first, second, use, want, failure string }{
		{"product/base", productAlias, b, `a(0)`, "i64", ""},
		{"product/diverges", productAlias, b, `b(1)`, "Never", ""},
		{"product/matching", productAlias, b, `let x:i64=a(0);x`, "i64", ""},
		{"product/downstream", productAlias, b, `a(0)+1`, "i64", ""},
		{"product/conflict", productAlias, b, `let x:Bool=a(0)`, "", "cannot assign i64 to Bool"},
		{"product/unknown", `fn a(n:i64){if n==0{return []};let again=(b,0)[0];again(n);true};`, b, `a(0)`, "", "cannot infer"},
		{"product/negative", `fn a(n:i64){if n==0{return 1};let pair=(0,b);pair[-1](n);true};`, b, `a(0)`, "i64", ""},
		{"product/chain", `fn a(n:i64){if n==0{return 1};let x=(0,(b,0));let y=x[1];y[0](n);true};`, b, `a(0)`, "i64", ""},
		{"product/branch", `fn a(n:i64){if n==0{return 1};let x=if n==1{(b,1)}else{(b,2)};x[0](n);true};`, b, `a(0)`, "i64", ""},
		{"product/destructure", `fn a(n:i64){if n==0{return 1};let (x,y)=(b,0);x(n);true};`, b, `a(0)`, "i64", ""},
		{"product/other", `fn a(n:i64){let x=(b,fn(k:i64){k});x[1](n);true};`, b, `a(0)`, "Bool", ""},
		{"branch/base", branch, b, `a(0)`, "i64", ""},
		{"branch/diverges", branch, b, `b(1)`, "Never", ""},
		{"branch/downstream", branch, b, `a(0)+1`, "i64", ""},
		{"branch/conflict", branch, b, `let x:Bool=a(0)`, "", "cannot assign i64 to Bool"},
		{"branch/chain", `fn a(n:i64){if n==0{return 1};let y=b;let x=if n==1{let z=y;z}else{b};x(n);true};`, b, `a(0)`, "i64", ""},
		{"branch/match", `fn a(n:i64){if n==0{return 1};let x=match n{1=>b,_=>b};x(n);true};`, b, `a(0)`, "i64", ""},
		{"branch/early", `fn a(n:i64){let x=if n==0{return 1}else{b};x(n);true};`, b, `a(0)`, "i64", ""},
		{"base", a, b, `a(0)`, "i64", ""},
		{"diverges", a, b, `b(1)`, "Never", ""},
		{"downstream", a, b, `a(0)+1`, "i64", ""},
		{"matching", a, b, `let x:i64=a(0);x`, "i64", ""},
		{"conflict", a, b, `let x:Bool=a(0)`, "", "cannot assign i64 to Bool"},
		{"unknown", `fn a(n:i64){if n==0{return []};let again=b;again(n);true};`, b, `a(0)`, "", "cannot infer"},
		{"chain", `fn a(n:i64){if n==0{return 1};let x=b;let y=x;y(n);true};`, b, `a(0)`, "i64", ""},
		{"tuple", `fn a(n:i64){let x=b;(if n==0{1}else{x(n);true},0)};`, b, `a(0)[0]+1`, "i64", ""},
		{"self", `fn a(n:i64){let x=a;x(n);true};`, ``, `a(0)`, "Never", ""},
		{"shadow", `fn a(n:i64){let x=b;if n==0{let x=fn(k:i64){k};x(n);true}else{x(n);0}};`, b, `a(0)`, "Bool", ""},
		{"mutable", `fn a(n:i64){let mut x=b;x=fn(k:i64){k};x(n);true};`, `fn b(n:i64){if n==0{0}else{a(n);0}};`, `a(0)`, "Bool", ""},
		{"wake", `fn a(n:i64){let x=b;x(n);true};`, `fn b(n:i64){if n==0{1}else{a(n);0}};`, `a(0)`, "Bool", ""},
		{"wrong-arg", `fn a(n:i64){if n==0{return 1};let x=b;x("bad");true};`, b, `a(0)`, "", "cannot assign String to i64"},
	} {
		for order, decls := range []string{tc.first + tc.second, tc.second + tc.first} {
			t.Run(tc.name+[]string{"/forward", "/reverse"}[order], func(t *testing.T) {
				source := decls + tc.use
				if tc.failure == "" {
					checkType(t, source, tc.want)
					return
				}
				r := engine.AnalyzeTypes("alias.mk", source)
				if r.Next != nil || len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, tc.failure) {
					t.Fatalf("want one %q; got %+v", tc.failure, r.Diagnostics)
				}
			})
		}
	}
}
