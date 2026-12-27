package cli

import (
	"strings"
	"testing"
)

const even = `fn isEven(n:i64){if n==0{true}else{isOdd(n-1)}};`
const odd = `fn isOdd(n:i64){if n==0{false}else{isEven(n-1)}};`

func TestRecursiveReturnEngineParity(t *testing.T) {
	const base = `fn a(n:i64){if n==0{1}else{b(n)}};`
	const diverges = `fn b(n:i64){b(n);a(n)};`
	const partial = `fn a(n:i64){if n==0{return 1};b(n);true};`
	const product = `fn a(n:i64){(if n==0{1}else{b(n);true},0)};`
	const flag = `fn flag(x:i64){true};`
	const eager = `fn a(n:i64){(if n==0{1}else{flag(b(n))},0)};`
	const alias = `fn a(n:i64){if n==0{return 1};if n==1{b(n)};let again=b;again(n);true};`
	const branch = `fn a(n:i64){if n==0{return 1};if n==1{b(n)};let again=if n==2{b}else{b};again(n);true};`
	const productAlias = `fn a(n:i64){if n==0{return 1};let again=(b,0)[0];again(n);true};`
	for _, tc := range []struct{ source, stdout, failure string }{
		{even + odd + `print(isEven(42))`, "true\n", ""},
		{productAlias + diverges + `print(a(0)+1)`, "2\n", ""},
		{diverges + productAlias + `print(a(0)+1)`, "2\n", ""},
		{`fn f(n:i64){fn inner(m:i64)->Bool{if m==0{f(0)}else{f(1)}};if n==0{1}else{f(n-1)}};f(1)`, "", "cannot assign i64 to Bool"},
		{branch + diverges + `print(a(0)+1)`, "2\n", ""},
		{diverges + branch + `print(a(0)+1)`, "2\n", ""},
		{`fn take(x:Bool){0};fn a(n:i64){if n==0{1}else{take(b(take(a(0))))}};fn b(n:i64){if n>0{a(n-1)};"s"};a(1)`, "", "cannot assign String to Bool"},
		{alias + diverges + `print(a(0)+1)`, "2\n", ""},
		{diverges + alias + `print(a(0)+1)`, "2\n", ""},
		{`fn take(x:Bool){0};fn f(n:i64){if n==0{1}else{take(if n==1{f(0)}else{f(n-1)})}};f(2)`, "", "cannot assign i64 to Bool"},
		{flag + eager + diverges + `print(a(0)[0]+1)`, "2\n", ""},
		{flag + diverges + eager + `print(a(0)[0]+1)`, "2\n", ""},
		{`fn flag(lazy x:i64){true};` + eager + diverges + `print(a(1)[0])`, "true\n", ""},
		{product + diverges + `print(a(0)[0]+1)`, "2\n", ""},
		{diverges + product + `print(a(0)[0]+1)`, "2\n", ""},
		{partial + diverges + `print(a(0)+1)`, "2\n", ""},
		{diverges + partial + `print(a(0)+1)`, "2\n", ""},
		{base + diverges + `fn unused()->Bool{b(1)};print(a(0)+1)`, "2\n", ""},
		{diverges + base + `fn unused()->Bool{b(1)};print(a(0)+1)`, "2\n", ""},
		{base + diverges + `fn g(x:i64){x};b(1)(g("bad"))`, "", "cannot assign String to i64"},
		{odd + even + `print(isOdd(7))`, "true\n", ""},
		{`fn a(n:i64){if n==0{return 1};b(n-1)};fn b(n:i64){if n==0{return "x"};a(n-1)};print(a(2));print(b(2))`, "1\nx\n", ""},
		{`fn a(n:i64){if n==0{1}else{n*b(n-1)}};fn b(n:i64){a(n)};print(a(5))`, "120\n", ""},
		{`fn spin(){spin()};print(42)`, "42\n", ""},
		{`fn f(){f();let x:i64=f()==1;x};print(42)`, "42\n", ""},
		{`fn take(lazy x:i64){0};fn f(){take(f()==1);f()};print(42)`, "42\n", ""},
		{`fn take(lazy x:i64){0};fn f(){f()};print(take(f()==1))`, "0\n", ""},
		{`fn f(){f();let x:i64=true;x};print(42)`, "", "cannot assign Bool to i64"},
		{`fn take(lazy x:i64){0};fn f(){take(true);f()};print(42)`, "", "cannot assign Bool to i64"},
		{`fn f(){-f()};fn g(){true && (g()<1)};fn h(){let x:i64=h()+1;x};print(42)`, "42\n", ""},
		{`fn spin(){spin()};fn eq(x){spin()==x};fn unused(){eq(1);eq(true)};print(42)`, "42\n", ""},
		{`fn f(n:i64){if n==0{1}else{let x:i64=f(n-1)+1;x}};print(f(2))`, "3\n", ""},
		{`fn f(){true && f()};fn g(){false || g()};print(42)`, "42\n", ""},
		{`fn a(n:i64){if n==0{1}else{b(n)+true}};` + diverges + `a(0)`, "", "operator + is not defined for Bool"},
		{diverges + `fn a(n:i64){if n==0{1}else{b(n)+true}};a(0)`, "", "operator + is not defined for Bool"},
		{`fn f(){false && f()};fn g(){true || g()};print(f());print(g())`, "false\ntrue\n", ""},
		{`fn f(x:Bool){x && f(false)};fn g(x:Bool){x || g(true)};print(f(true));print(g(false))`, "false\ntrue\n", ""},
		{`fn spin(){spin()};fn g(x:i64){x};fn unused(){spin()(g(1))};print(42)`, "42\n", ""},
		{`fn spin(){spin()};fn unused(){spin().map(1)};print(42)`, "42\n", ""},
		{`fn spin(){spin()};fn unused(){spin()[0,1]};fn other(){spin()[:1]};print(42)`, "42\n", ""},
		{`fn f(x,n:i64){if n==0{x}else{f(f(x,n-1),n-1)}};print(f(42,1))`, "42\n", ""},
		{`fn outer(x){let mut v=x;fn f(n:i64){if n==0{v}else{v=f(n-1);v}};f(1)};print(outer(42))`, "42\n", ""},
		{`fn f(n:i64){f(f(n))};fn unused(){f(42)};print(42)`, "42\n", ""},
		{`fn f(n:i64){f(n)+1};fn unused(){1+f(42)};print(42)`, "42\n", ""},
		{`fn f(n:i64){f(f(n))};fn g(x:i64){x};f(42)(g("bad"))`, "", "cannot assign String to i64"},
		{`fn spin(){spin()};fn g(x:i64){x};spin()(g("bad"))`, "", "cannot assign String to i64"},
		{`fn a(n:i64)->Bool{if n==0{true}else{b(n-1)}};fn b(n:i64){a(n-1)};print(b(3))`, "true\n", ""},
		{`fn make(x:i64){let mut v=x;fn a(n:i64){v+=1;if n==0{v}else{b(n-1)}};fn b(n:i64){a(n-1)};a};let run=make(40);print(run(2))`, "42\n", ""},
		{`fn g(){40};fn f(){g()+2};fn g(){0};print(f())`, "42\n", ""},
		{`fn f(){id(42)};fn id(x){x};print(f())`, "42\n", ""},
		{`fn id(x){x};fn f(n:i64){if n==0{1}else{id(f(n-1))}};print(f(2))`, "1\n", ""},
		{`fn id(x){x};fn f(){id(f())};print(42)`, "42\n", ""},
		{`fn a(n:i64){let x=n;b(x);42};fn b(n:i64){let x=n;a(x);true};print(42)`, "42\n", ""},
		{`fn f(n:i64){let x=[n][0];f(n);42};print(42)`, "42\n", ""},
		{`fn a(n:i64){let x=[n][0];b(n);42};fn b(n:i64){let y=[n][0];a(n);true};print(42)`, "42\n", ""},
		{`fn f(n:i64)->Bool{let bad:Bool=1;if n>0{f(n-1)};let result="x"}`, "", "cannot assign String to Bool"},
		{`fn f(n:i64){let bad:Bool=1;if n==0{0}else{[f(n-1)]}}`, "", "growing recursive type"},
		{`fn a(n:i64){if n==0{1/n}else{b(n-1)}};fn b(n:i64){a(n-1)};a(2)`, "", "division by zero"},
		{`fn a()->Bool{b()};fn b(){if true{1}else{a()}}`, "", "cannot assign"},
		{`fn a(){[b()]};fn b(){a()}`, "", "growing recursive type"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			assertRecursiveReturnParity(t, tc.source, recursiveReturnExpectation{tc.stdout, tc.failure})
		})
	}
}

type recursiveReturnResult struct {
	code       int
	stdout     string
	diagnostic string
}

type recursiveReturnExpectation struct {
	stdout  string
	failure string
}

func assertRecursiveReturnParity(t *testing.T, source string, want recursiveReturnExpectation) {
	t.Helper()
	path := writeProgram(t, source)
	code, out, diag := invoke([]string{"run", "--types", path}, "")
	interpreter := recursiveReturnResult{code, out, diag}
	assertRecursiveReturnResult(t, "interpreter", interpreter, want)
	status, output, diagnostic := invoke([]string{"run", "--engine=vm", path}, "")
	machine := recursiveReturnResult{status, output, diagnostic}
	assertRecursiveReturnResult(t, "VM", machine, want)
	if machine != interpreter {
		t.Fatalf("VM: %+v; interpreter: %+v", machine, interpreter)
	}
}

func assertRecursiveReturnResult(t *testing.T, engine string, got recursiveReturnResult, want recursiveReturnExpectation) {
	t.Helper()
	if got.stdout != want.stdout {
		t.Fatalf("%s stdout = %q, want %q", engine, got.stdout, want.stdout)
	}
	if want.failure == "" {
		if got.code != ExitOK || got.diagnostic != "" {
			t.Fatalf("%s: %+v", engine, got)
		}
		return
	}
	if got.code != ExitFailure || !strings.Contains(got.diagnostic, want.failure) {
		t.Fatalf("%s: %+v", engine, got)
	}
}

func TestRecursiveReturnREPLRollback(t *testing.T) {
	input := "let keep=41\nfn a(){b()};fn b(){[a()]}\na()\nb()\nkeep+1\n" + even + odd + "()\nisEven(42)\nexit\n"
	for _, mode := range []string{"--types", "--engine=vm"} {
		code, out, diag := invoke([]string{"repl", mode}, input)
		if code != ExitOK || !strings.Contains(out, ">> 42\n") || !strings.Contains(out, ">> true\n") ||
			strings.Count(diag, "growing recursive type") != 1 || !strings.Contains(diag, "identifier not found: a") ||
			!strings.Contains(diag, "identifier not found: b") {
			t.Fatalf("%s: %d %q %q", mode, code, out, diag)
		}
	}
}
