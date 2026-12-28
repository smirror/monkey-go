package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func expectVerifyOutput(t *testing.T, args []string, want string) {
	t.Helper()
	code, out, errOut := invoke(args, "")
	if code != ExitOK || errOut != "" {
		t.Fatalf("%v: exit %d, stderr %q", args, code, errOut)
	}
	if out != want {
		t.Fatalf("%v: stdout %q, want %q", args, out, want)
	}
}

func expectVerifyError(t *testing.T, args []string, messages ...string) {
	t.Helper()
	code, out, errOut := invoke(args, "")
	if code != ExitFailure || out != "" {
		t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, code, out, errOut)
	}
	for _, message := range messages {
		if !strings.Contains(errOut, message) {
			t.Fatalf("%v: missing %q in stderr %q", args, message, errOut)
		}
	}
}

func TestVerifyTotalOptIn(t *testing.T) {
	t.Setenv("PATH", "") // no solver
	path := writeProgram(t, `enum List { Nil, Cons(i64, List) }
fn total(xs:List)->i64 {
    match xs { List.Nil=>0, List.Cons(_,rest)=>1+total(rest) }
}
fn partial(n:i64)->i64 { partial(n) }
print(total(List.Cons(42,List.Nil)))`)
	expectVerifyOutput(t, []string{"verify", "--total", "--function", "total", path},
		"total: structurally terminating; matches exhaustive; arithmetic safety not checked\n")
	expectVerifyOutput(t, []string{"run", "--types", path}, "1\n")
	expectVerifyError(t, []string{"verify", "--function", "total", "--emit-smt", path}, "recursion bound")
}

func TestVerifyTotalDiagnostics(t *testing.T) {
	const prefix = "enum List { Nil, Cons(i64, List) }\nfn f(xs:List)->i64 {\n"
	for _, tc := range []struct{ body, location, reason string }{
		{"    f(xs)\n}", ":3:5:", "decreases structurally"},
		{"    match xs { List.Nil=>0 }\n}", ":3:5:", "non-exhaustive match"},
		{"    match xs { List.Nil=>0, List.Cons(_,t) if true=>f(t) }\n}", ":3:5:", "non-exhaustive match"},
	} {
		path := writeProgram(t, prefix+tc.body)
		expectVerifyError(t, []string{"verify", "--total", "--function", "f", path}, path+tc.location, tc.reason)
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

func TestVerifyWithoutSolver(t *testing.T) {
	t.Setenv("PATH", "")
	path := writeProgram(t, `fn f(n:i64){1/n}`)
	expectVerifyError(t, []string{"verify", "--function", "f", path}, "verification error", "install z3")
	expectVerifyOutput(t, []string{"verify", "--total", "--function", "f", path},
		"f: structurally terminating; matches exhaustive; arithmetic safety not checked\n")
}

func TestVerifyInputFailures(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.mk")
	expectVerifyError(t, []string{"verify", "--total", "--function", "f", missing}, "io error:", "missing.mk")
	for _, option := range []string{"--timeout=0s", "--backend=total", "--total=invalid"} {
		code, out, errOut := invoke([]string{"verify", "--function", "f", option, missing}, "")
		if code != ExitUsage || out != "" {
			t.Fatalf("%s: exit %d, stdout %q", option, code, out)
		}
		if !strings.Contains(errOut, usage) {
			t.Fatalf("%s: missing usage: %s", option, errOut)
		}
	}
}

func TestVerifyOutputFailures(t *testing.T) {
	path := writeProgram(t, `fn f(n:i64){n}`)
	for _, mode := range []string{"--total", "--emit-smt"} {
		var errOut strings.Builder
		args := []string{"verify", mode, "--function", "f", path}
		code := Run(args, Streams{Out: brokenWriter{}, Err: &errOut})
		expectVerifyWriteFailure(t, code, errOut.String())
	}
}

func TestVerifyTotalIndependentOfSMT(t *testing.T) {
	requireZ3(t)
	bounded := writeProgram(t, `fn f(n:u8)->u8{if n==0 {0} else {f(0)}}`)
	expectVerifyOutput(t, []string{"verify", "--function", "f", "--max-recursion-depth=2", bounded}, "f: verified\n")
	expectVerifyError(t, []string{"verify", "--function", "f", "--total", bounded}, "termination unknown")

	unsafe := writeProgram(t, `fn divide(x:i64){1/x}; fn f(n:i64){divide(n)}`)
	code, out, errOut := invoke([]string{"verify", "--function", "f", "--max-recursion-depth=2", unsafe}, "")
	if code != ExitFailure || errOut != "" {
		t.Fatal(code, out, errOut)
	}
	if !strings.Contains(out, "f: failed\n") || !strings.Contains(out, "reachable recursion or loop cutoff") {
		t.Fatal(out)
	}
	expectVerifyOutput(t, []string{"verify", "--function", "f", "--total", unsafe},
		"f: structurally terminating; matches exhaustive; arithmetic safety not checked\n")
}
