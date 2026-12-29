package typecheck_test

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
)

func TestRecursiveReturnDetachedExpressions(t *testing.T) {
	for _, tc := range []struct{ name, prefix, body string }{
		{"unreachable", "", `f();let x:i64=f()==1;x`},
		{"lazy", `fn take(lazy x:i64){0};`, `take(f()==1);f()`},
		{"after-return", "", `return f();let x:i64=f()!=1;x`},
		{"after-let", "", `let y=f();let x:i64=f()==1;x`},
		{"alias", "", `f();let again=f;let x:i64=again()==1;x`},
		{"later-arg", `fn take(x:i64,y:i64){0};`, `take(f(),f()==1)`},
		{"later-element", "", `(f(),1+(f()==1))`},
		{"condition", "", `if f(){let x:i64=f()==1;x}else{1+(f()==1)}`},
		{"loop", "", `while f(){let x:i64=f()==1}`},
		{"match", "", `f();match 1{_=>1+(f()==1)}`},
		{"lazy-nested", `fn take(lazy x:i64){0};`, `take(if true{f()==1}else{0});f()`},
		{"skipped-logical", "", `false && (1+(f()==1)==0);f()`},
		{"closure", "", `let inner=fn()->i64{f()==1};f()`},
		{"annotated-destructure", "", `let (x,b):Tuple<i64,Bool>=(42,true);f()`},
		{"matrix-coordinate", "", `let m=[1,2;3,4];m[0,1];f()`},
		{"detached-slice", "", `f()[0:1]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkType(t, tc.prefix+`fn f(){`+tc.body+`};f()`, "Never")
			a := `fn f(){` + strings.ReplaceAll(tc.body, "f()", "g()") + `};`
			const b = `fn g(){f()};`
			for _, decls := range []string{a + b, b + a} {
				checkType(t, tc.prefix+decls+`f()`, "Never")
			}
		})
	}
}

func assertDetachedTypeError(t *testing.T, source string) {
	t.Helper()
	r := engine.AnalyzeTypes("detached.mk", source)
	if r.Next != nil {
		t.Errorf("%s: invalid source was accepted", source)
	}
	if len(r.Diagnostics) != 1 {
		t.Errorf("%s: expected one diagnostic, got %+v", source, r.Diagnostics)
		return
	}
	if r.Diagnostics[0].Message != "cannot assign Bool to i64" {
		t.Errorf("%s: unexpected diagnostic: %+v", source, r.Diagnostics[0])
	}
}

func TestRecursiveReturnDetachedBoundaries(t *testing.T) {
	const lazy = `fn take(lazy x:i64){0};`
	checkType(t, `fn f(){f();return 1};f()`, "Never")
	checkType(t, `fn f(){return f();return true};f()`, "Never")
	checkType(t, `fn f(n:i64){if n==0{return 1};return f(n-1);return true};f(1)`, "i64")
	checkType(t, lazy+`fn f(){take(if true{return 1}else{0});f()};f()`, "Never")
	checkType(t, lazy+`fn f(){take(f());1};f()`, "i64")
	checkType(t, `fn f(){let inner=fn(){return 1};f()};f()`, "Never")
	for _, source := range []string{
		`fn f(){f();let x:i64=true;x};f()`,
		lazy + `fn f(){take(true);f()};f()`,
		`fn f(){return f();let x:i64=true;x};f()`,
		`fn f(){if f(){let x:i64=true;x}else{1}};f()`,
	} {
		assertDetachedTypeError(t, source)

	}
	// A non-returning match subject remains invalid by the match rules.
	reject(t, `fn f(){match f(){_=>1+(f()==1)}};f()`, "match subject has no normal value")
	checkBoolAdditionError(t, `fn f(){f();f()+true};f()`)
	checkBoolAdditionError(t, lazy+`fn f(){take(f()+true);f()};f()`)
}
