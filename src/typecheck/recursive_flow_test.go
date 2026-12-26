package typecheck_test

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
)

func TestRecursiveReturnForwarding(t *testing.T) {
	const id = `fn id(x){x};`
	const countdown = `fn f(n:i64){if n==0{1}else{id(f(n-1))}};`
	const first = `fn a(n:i64){let x=n;let y=x-1;b(y);42};`
	const second = `fn b(n:i64){let z=n;a(z);true};`
	for _, tc := range []struct{ name, source, want string }{
		{"identity/no-base", id + `fn f(){id(f())};f()`, "Never"},
		{"identity/base", id + countdown + `f(2)`, "i64"},
		{"identity/downstream", id + countdown + `f(2)+1`, "i64"},
		{"identity/nested", id + `fn f(n:i64){if n==0{"ok"}else{id(id(f(n-1)))}};f(2)`, "String"},
		{"identity/mutual", id + `fn a(n:i64){id(b(n))};fn b(n:i64){if n==0{true}else{id(a(n-1))}};a(2)`, "Bool"},
		{"identity/other-parameter", `fn pick(x,y){y};fn f(n:i64){if n==0{1}else{pick(true,f(n-1))}};f(2)`, "i64"},
		{"strict/direct", `fn f(n:i64){let x=n;f(x);42};f(1)`, "Never"},
		{"strict/mutual", first + second + `a(1)`, "Never"},
		{"strict/reversed", second + first + `a(1)`, "Never"},
		{"strict/ordinary-call", id + `fn f(n:i64){let x=id(n);f(x);42};f(1)`, "Never"},
		{"strict/initializer", `fn f(n:i64){let z=[n];f(n);42};f(1)`, "Never"},
		{"strict/index", `fn f(n:i64){let x=[n][0];f(n);42};f(1)`, "Never"},
		{"strict/index-mutual", `fn a(n:i64){let x=[n][0];b(n);42};fn b(n:i64){let y=[n][0];a(n);true};a(1)`, "Never"},
		{"strict/index-reversed", `fn b(n:i64){let y=[n][0];a(n);true};fn a(n:i64){let x=[n][0];b(n);42};b(1)`, "Never"},
		{"strict/index-operand", `fn f(n:i64){let x=[n][f(n)];42};f(1)`, "Never"},
		{"strict/slice", `fn f(n:i64){let x=[n][:];f(n);42};f(1)`, "Never"},
		{"strict/hash", `fn f(n:i64){let x={"n":n};f(n);42};f(1)`, "Never"},
		{"strict/record", `struct X{x:i64};fn f(n:i64){let y=X{x:n};f(n);42};f(1)`, "Never"},
		{"strict/loops", `fn f(n:i64){for i in range(n){let z=i};while false{break};f(n);42};f(1)`, "Never"},
		{"open/index-return", `fn f(n:i64){let x=[n][if n==0{return 1}else{0}];f(n-1)};f(1)`, "i64"},
		{"strict/branch", `fn f(n:i64){let x=if n==0{1}else{n};f(x);42};f(1)`, "Never"},
		{"strict/all-branches", `fn f(n:i64){if n==0{f(n)}else{f(n-1)};42};f(1)`, "Never"},
		{"strict/separate-targets", `fn a(n:i64){if n==0{b(n)}else{c(n-1)};42};fn b(n:i64){a(n)};fn c(n:i64){a(n)};a(1)`, "Never"},
		{"strict/one-open", `fn f(n:i64){if n==0{f(n)}else{n};42};f(1)`, "i64"},
		{"strict/early-return", `fn f(n:i64){let x=n;if x==0{return true};f(x-1);42};f(1)`, "Union<Bool,i64>"},
		{"strict/by-name", `fn skip(lazy n:i64){1};fn f(n:i64){let x=n;skip(f(x));42};f(1)`, "i64"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestRecursiveReturnMixedComponents(t *testing.T) {
	const a = `fn a(n:i64){if n==0{1}else{b(n)}};`
	const b = `fn b(n:i64){b(n);a(n)};`
	const partial = `fn a(n:i64){if n==0{return 1};b(n);true};`
	const bridge = `fn b(n:i64){b(n);c(n)};`
	const c = `fn c(n:i64){if n==0{true}else{a(n)}};`
	for _, tc := range []struct{ name, first, rest, use, want, failure string }{
		{"base", a, b, `a(0)`, "i64", ""},
		{"diverges", a, b, `b(1)`, "Never", ""},
		{"matching", a, b, `let x:i64=a(0);x+1`, "i64", ""},
		{"conflicting", a, b, `let x:Bool=a(0)`, "", "cannot assign i64 to Bool"},
		{"unknown", `fn a(n:i64){if n==0{[]}else{b(n)}};`, b, `a(0)`, "", "cannot infer"},
		{"argument", a, b, `b("bad")`, "", "cannot assign String to i64"},
		{"downstream", a, b, `let x:Bool=b(1);42`, "Never", ""},
		{"dead-error", a, b, `fn g(x:i64){x};b(1)(g("bad"))`, "", "cannot assign String to i64"},
		{"partial/base", partial, b, `a(0)`, "i64", ""},
		{"partial/diverges", partial, b, `b(1)`, "Never", ""},
		{"partial/downstream", partial, b, `a(0)+1`, "i64", ""},
		{"partial/matching", partial, b, `let x:i64=a(0);x`, "i64", ""},
		{"partial/conflict", partial, b, `let x:Bool=a(0)`, "", "cannot assign i64 to Bool"},
		{"partial/unknown", `fn a(n:i64){if n==0{return []};b(n);true};`, b, `a(0)`, "", "cannot infer"},
		{"partial/explicit", `fn a(n:i64){if n==0{return 1};b(n);return true};`, b, `a(0)`, "i64", ""},
		{"partial/if", `fn a(n:i64){if n==0{1}else{b(n);true}};`, b, `a(0)`, "i64", ""},
		{"partial/return-if", `fn a(n:i64){return if n==0{1}else{b(n);true}};`, b, `a(0)`, "i64", ""},
		{"partial/match", `fn a(n:i64){match n {0=>1,_=>{b(n);true}}};`, b, `a(0)`, "i64", ""},
		{"partial/initializer", `fn a(n:i64){let x=if n==0{return 1}else{b(n)};true};`, b, `a(0)`, "i64", ""},
		{"partial/binding", `fn a(n:i64){let x=if n==0{1}else{b(n);true};x};`, b, `a(0)+1`, "i64", ""},
		{"partial/nested", `fn a(n:i64){if n==0{return 1};if true{b(n)};true};`, b, `a(0)`, "i64", ""},
		{"partial/strict-order", `fn a(n:i64){if n==0{return 1};(b(n),if n>0{return true}else{0});false};`, b, `a(0)`, "i64", ""},
		{"partial/dead-error", `fn a(n:i64){if n==0{return 1};b(n);let x:Bool=1};`, b, `a(0)`, "", "cannot assign i64 to Bool"},
		{"partial/live-tail", `fn a(n:i64){if n==0{return 1};if n>1{b(n)};true};`, b, `a(1)`, "Union<Bool,i64>", ""},
		{"partial/live-call", partial, `fn b(n:i64){if n==1{0}else{a(n)}};`, `a(1)`, "Union<Bool,i64>", ""},
		{"bridge-source", a, bridge + c, `a(0)`, "i64", ""},
		{"bridge-diverges", a, bridge + c, `b(1)`, "Never", ""},
		{"bridge-user", a, bridge + c, `c(0)`, "Union<Bool,i64>", ""},
		{"growth", a, `fn b(n:i64){b(n);[a(n)]};`, `a(0)`, "", "growing recursive type in b"},
	} {
		for order, decls := range []string{tc.first + tc.rest, tc.rest + tc.first} {
			t.Run(tc.name+[]string{"/forward", "/reverse"}[order], func(t *testing.T) {
				source := decls + tc.use
				if tc.failure == "" {
					checkType(t, source, tc.want)
					return
				}
				r := engine.AnalyzeTypes("mixed.mk", source)
				if r.Next != nil || len(r.Diagnostics) != 1 || !strings.Contains(r.Diagnostics[0].Message, tc.failure) {
					t.Fatalf("want one %q; got %+v", tc.failure, r.Diagnostics)
				}
			})
		}
	}
}

func TestRecursiveReturnCompositePaths(t *testing.T) {
	const branch = `if n==0{1}else{b(n);true}`
	const b = `fn b(n:i64){b(n);a(n)};`
	for _, tc := range []struct{ name, body, use, want string }{
		{"tuple", `(` + branch + `,0)`, `a(0)`, "Tuple<i64,i64>"},
		{"diverges", `(` + branch + `,0)`, `b(1)`, "Never"},
		{"indexed", `(` + branch + `,0)`, `a(0)[0]+1`, "i64"},
		{"array", `[` + branch + `]`, `a(0)`, "Array<i64>"},
		{"matrix", `[` + branch + `;0]`, `a(0)`, "Matrix<i64>"},
		{"hash", `{"x":` + branch + `}`, `a(0)`, "HashMap<String,i64>"},
		{"nested", `([(` + branch + `,0)],true)`, `a(0)`, "Tuple<Array<Tuple<i64,i64>>,Bool>"},
		{"identity", `id(` + branch + `)`, `a(0)+1`, "i64"},
		{"internal-use", `let x=(` + branch + `,0);x[0]+1`, `a(0)`, "i64"},
		{"internal-annotation", `let x:i64=` + branch + `;x`, `a(0)`, "i64"},
		{"live-union", `([` + branch + `,true],0)`, `a(0)`, "Tuple<Array<Union<Bool,i64>>,i64>"},
	} {
		a := `fn a(n:i64){` + tc.body + `};`
		for order, decls := range []string{a + b, b + a} {
			t.Run(tc.name+[]string{"/forward", "/reverse"}[order], func(t *testing.T) {
				checkType(t, `fn id(x){x};`+decls+tc.use, tc.want)
			})
		}
	}
}

func TestRecursiveReturnStrictOperands(t *testing.T) {
	const flag = `fn flag(x:i64){true};`
	const b = `fn b(n:i64){b(n);a(n)};`
	for _, tc := range []struct{ name, helpers, expr, use, want string }{
		{"tuple", flag, `flag(b(n))`, `a(0)`, "Tuple<i64,i64>"},
		{"diverges", flag, `flag(b(n))`, `b(1)`, "Never"},
		{"matching", flag, `flag(b(n))`, `let x:i64=a(0)[0];x`, "i64"},
		{"downstream", flag, `flag(b(n))`, `a(0)[0]+1`, "i64"},
		{"untyped-parameter", `fn flag(x){true};`, `flag(b(n))`, `a(0)`, "Tuple<i64,i64>"},
		{"alias", flag + `let g=flag;`, `g(b(n))`, `a(0)`, "Tuple<i64,i64>"},
		{"nested", flag + `fn name(x:Bool){"ok"};`, `name(flag(b(n)))`, `a(0)`, "Tuple<i64,i64>"},
		{"second", `fn pick(x:Bool,y:i64){x};`, `pick(true,b(n))`, `a(0)`, "Tuple<i64,i64>"},
		{"direct", ``, `(fn(x:i64){true})(b(n))`, `a(0)`, "Tuple<i64,i64>"},
		{"array", flag, `[flag(b(n))]`, `a(0)`, "Tuple<i64,i64>"},
		{"hash", flag, `{"x":flag(b(n))}`, `a(0)`, "Tuple<i64,i64>"},
		{"lazy", `fn flag(lazy x:i64){true};`, `flag(b(n))`, `a(0)`, "Tuple<Union<Bool,i64>,i64>"},
		{"short-circuit", flag, `n==1 || flag(b(n))`, `a(0)`, "Tuple<Union<Bool,i64>,i64>"},
	} {
		a := `fn a(n:i64){(if n==0{1}else{` + tc.expr + `},0)};`
		for order, decls := range []string{a + b, b + a} {
			t.Run(tc.name+[]string{"/forward", "/reverse"}[order], func(t *testing.T) {
				checkType(t, tc.helpers+decls+tc.use, tc.want)
			})
		}
	}
}

func TestRecursiveReturnIndependentDiagnostics(t *testing.T) {
	const bad = `let bad:Bool=1;`
	const mismatch = "cannot assign i64 to Bool"
	const growth = "growing recursive type"
	for _, tc := range []struct {
		name, source string
		messages     []string
	}{
		{"direct", `fn f(n:i64){` + bad + `if n==0{0}else{[f(n-1)]}}`, []string{mismatch, growth}},
		// Unlike flag(b(n)), directly embedding b's result in a constructor
		// forms a structural cycle that must still be rejected before pruning.
		{"strict-array-growth", `fn a(n:i64){(if n==0{1}else{[b(n)]},0)};fn b(n:i64){b(n);a(n)}`, []string{growth}},
		{"strict-array-growth-reverse", `fn b(n:i64){b(n);a(n)};fn a(n:i64){(if n==0{1}else{[b(n)]},0)}`, []string{growth}},
		{"strict-hash-growth", `fn a(n:i64){(if n==0{1}else{{"x":b(n)}},0)};fn b(n:i64){b(n);a(n)}`, []string{growth}},
		{"strict-hash-growth-reverse", `fn b(n:i64){b(n);a(n)};fn a(n:i64){(if n==0{1}else{{"x":b(n)}},0)}`, []string{growth}},
		{"strict-conflict", `fn flag(x:i64){true};fn a(n:i64){(if n==0{1}else{flag(b(n))},0)};fn b(n:i64){b(n);a(n)};let y:Bool=a(0)[0]`, []string{mismatch}},
		{"strict-unknown", `fn flag(x:i64){true};fn a(n:i64){(if n==0{[]}else{flag(b(n))},0)};fn b(n:i64){b(n);a(n)};a(0)`, []string{"cannot infer"}},
		{"strict-later-error", `fn flag(x:i64,y:Bool){true};fn a(n:i64){(if n==0{1}else{flag(b(n),1)},0)};fn b(n:i64){b(n);a(n)};a(0)`, []string{mismatch}},
		{"composite-conflict", `fn a(n:i64){(if n==0{1}else{b(n);true},0)};fn b(n:i64){b(n);a(n)};let x:Bool=a(0)[0]`, []string{mismatch}},
		{"composite-unknown", `fn a(n:i64){(if n==0{[]}else{b(n);true},0)};fn b(n:i64){b(n);a(n)};a(0)`, []string{"cannot infer"}},
		{"composite-bad-arg", `fn a(n:i64){(if n==0{1}else{b("bad");true},0)};fn b(n:i64){b(n);a(n)};a(0)`, []string{"cannot assign String to i64"}},
		{"composite-dead-error", `fn a(n:i64){(if n==0{1}else{b(n);let bad:Bool=1;true},0)};fn b(n:i64){b(n);a(n)};a(0)`, []string{mismatch}},
		{"annotated-let", `fn f(n:i64)->Bool{let bad:Bool=1;if n>0{f(n-1)};let result="x"}`, []string{mismatch, "cannot assign String to Bool"}},
		{"annotated-let-single", `fn f(n:i64)->Bool{if n>0{f(n-1)};let result="x"}`, []string{"cannot assign String to Bool"}},
		{"annotated-branch", `fn f(n:i64)->Bool{if n==0{let bad:Bool=1;let result="x"}else{f(n-1)}}`, []string{mismatch, "cannot assign String to Bool"}},
		{"annotated-match", `fn f(n:i64)->Bool{match n {0=>{let bad:Bool=1;let result="x"},_=>f(n-1)}}`, []string{mismatch, "cannot assign String to Bool"}},
		{"annotated-match-expr", `fn f(n:i64)->Bool{match n {0=>"x",_=>f(n-1)}}`, []string{"cannot assign String to Bool"}},
		{"annotated-mutual", `fn f(n:i64)->Bool{let bad:Bool=1;if n>0{g(n-1)};let result="x"};fn g(n:i64){f(n)}`, []string{mismatch, "cannot assign String to Bool"}},
		{"annotated-control", `fn f(n:i64)->Bool{let bad:Bool=1;while false{f(n-1)}}`, []string{mismatch, "cannot assign Unit to Bool"}},
		{"annotated-correct", `fn f(n:i64)->Bool{let bad:Bool=1;if n>0{f(n-1)};let result=true}`, []string{mismatch}},
		{"mutual", `fn a(){` + bad + `b()};fn b(){[a()]}`, []string{mismatch, growth}},
		{"mutual-reversed", `fn b(){[a()]};fn a(){` + bad + `b()}`, []string{mismatch, growth}},
		{"argument", `fn f(n:i64){` + bad + `if n==0{true}else{f(f(n-1))}}`, []string{mismatch, "cannot assign Bool to i64"}},
		{"identity-conflict", `fn id(x){x};fn f(n:i64){if n==0{1}else{id(f(n-1))}};let y:Bool=f(2)`, []string{mismatch}},
		{"identity-unknown", `fn id(x){x};fn f(n:i64){if n==0{[]}else{id(f(n-1))}};f(2)`, []string{"cannot infer"}},
		{"identity-growth", `fn id(x){x};fn f(n:i64){if n==0{0}else{[id(f(n-1))]}}`, []string{growth}},
		{"generic-growth", `fn wrap(x){[x]};fn f(){wrap(f())}`, []string{growth}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := engine.AnalyzeTypes("returns.mk", tc.source)
			if r.Next != nil || len(r.Diagnostics) != len(tc.messages) {
				t.Fatalf("want %v; got %+v", tc.messages, r.Diagnostics)
			}
			for _, message := range tc.messages {
				count := 0
				for _, d := range r.Diagnostics {
					if strings.Contains(d.Message, message) && d.Span.Source != nil {
						count++
					}
				}
				if count != 1 {
					t.Errorf("want one %q; got %+v", message, r.Diagnostics)
				}
			}
		})
	}
}
