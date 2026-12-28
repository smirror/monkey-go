package cli

import (
	"strings"
	"testing"
)

func TestVerifyTotalOptIn(t *testing.T) {
	t.Setenv("PATH", "") // no solver
	path := writeProgram(t, `enum List { Nil, Cons(i64, List) }
fn total(xs:List)->i64 {
    match xs { List.Nil=>0, List.Cons(_,rest)=>1+total(rest) }
}
fn partial(n:i64)->i64 { partial(n) }
print(total(List.Cons(42,List.Nil)))`)
	code, out, errOut := invoke([]string{"verify", "--total", "--function", "total", path}, "")
	if code != ExitOK || errOut != "" || out != "total: structurally terminating; matches exhaustive; arithmetic safety not checked\n" {
		t.Fatal(code, out, errOut)
	}
	code, out, errOut = invoke([]string{"run", "--types", path}, "")
	if code != ExitOK || out != "1\n" || errOut != "" {
		t.Fatal(code, out, errOut)
	}
	code, out, errOut = invoke([]string{"verify", "--function", "total", "--emit-smt", path}, "")
	if code != ExitFailure || out != "" || !strings.Contains(errOut, "recursion bound") {
		t.Fatal(code, out, errOut)
	}
}

func TestVerifyTotalDiagnostics(t *testing.T) {
	const prefix = "enum List { Nil, Cons(i64, List) }\nfn f(xs:List)->i64 {\n"
	for _, tc := range []struct{ body, location, reason string }{
		{"    f(xs)\n}", ":3:5:", "decreases structurally"},
		{"    match xs { List.Nil=>0 }\n}", ":3:5:", "non-exhaustive match"},
		{"    match xs { List.Nil=>0, List.Cons(_,t) if true=>f(t) }\n}", ":3:5:", "non-exhaustive match"},
	} {
		path := writeProgram(t, prefix+tc.body)
		code, out, errOut := invoke([]string{"verify", "--total", "--function", "f", path}, "")
		if code != ExitFailure || out != "" || !strings.Contains(errOut, path+tc.location) || !strings.Contains(errOut, tc.reason) {
			t.Fatal(code, out, errOut)
		}
	}
}

func TestVerifyTotalRejectsSolverOptions(t *testing.T) {
	for _, option := range []string{"--max-recursion-depth=4", "--max-loop-iterations=1", "--emit-smt", "--prove", "--requires=g", "--ensures=g", "--timeout=2s", "--backend=smt"} {
		code, _, errOut := invoke([]string{"verify", "--total", "--function", "f", option, "unused.mk"}, "")
		if code != ExitUsage || !strings.Contains(errOut, "--total cannot be combined") {
			t.Fatal(option, code, errOut)
		}
	}
}

func TestVerifyTotalIndependentOfSMT(t *testing.T) {
	requireZ3(t)
	for _, tc := range []struct {
		source          string
		smt, structural int
		message         string
	}{
		{`fn f(n:u8)->u8{if n==0 {0} else {f(0)}}`, ExitOK, ExitFailure, "termination unknown"},
		{`fn divide(x:i64){1/x}; fn f(n:i64){divide(n)}`, ExitFailure, ExitOK, "arithmetic safety not checked"},
	} {
		path := writeProgram(t, tc.source)
		code, out, errOut := invoke([]string{"verify", "--function", "f", "--max-recursion-depth=2", path}, "")
		if code != tc.smt || errOut != "" {
			t.Fatal(code, out, errOut)
		}
		code, out, errOut = invoke([]string{"verify", "--function", "f", "--total", path}, "")
		if code != tc.structural || !strings.Contains(out+errOut, tc.message) || strings.Contains(out, "verified") {
			t.Fatal(code, out, errOut)
		}
	}
}
