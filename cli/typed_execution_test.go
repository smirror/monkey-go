package cli

import (
	"strings"
	"testing"
)

func TestOptInTypedRun(t *testing.T) {
	path := writeProgram(t, "let id = fn[T](x: T) -> T { x }; let n: f64 = id[f64](2); print(type(n), n)")
	code, out, errOut := invoke([]string{"run", "--types", path}, "")
	if code != ExitOK || out != "FLOAT\n2.0\n" || errOut != "" {
		t.Fatalf("typed run: %d, %q, %q", code, out, errOut)
	}
	bad := writeProgram(t, "print(42); let n: i64 = \"bad\"")
	code, out, errOut = invoke([]string{"run", "--types", bad}, "")
	if code != ExitFailure || out != "" || !strings.Contains(errOut, "type error:") {
		t.Fatalf("typed run failed open: %d, %q, %q", code, out, errOut)
	}
	code, out, errOut = invoke([]string{"run", writeProgram(t, "if (1) { print(42) }")}, "")
	if code != ExitOK || out != "42\n" || errOut != "" {
		t.Fatalf("dynamic compatibility changed: %d, %q, %q", code, out, errOut)
	}
}

func TestOptInTypedREPLRetainsExecutedState(t *testing.T) {
	source := "let mut n: i64 = 1;\nn = 2; 1 / 0; let n = \"skip\";\nprint(n)\nn = \"bad\"\nprint(n + 1)\nexit\n"
	code, out, errOut := invoke([]string{"repl", "--types"}, source)
	if code != ExitOK || !strings.Contains(out, "2\n()\n") || !strings.Contains(out, "3\n()\n") ||
		!strings.Contains(errOut, "runtime error: division by zero") || !strings.Contains(errOut, "type error: cannot assign String to i64") {
		t.Fatalf("typed repl: %d, %q, %q", code, out, errOut)
	}
}
