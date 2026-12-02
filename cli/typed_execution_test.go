package cli

import (
	"strings"
	"testing"
)

func assertTypedCommand(t *testing.T, args []string, input string, wantCode int) (string, string) {
	t.Helper()
	code, out, errOut := invoke(args, input)
	if code != wantCode {
		t.Fatalf("exit=%d, want %d; stdout=%q stderr=%q", code, wantCode, out, errOut)
	}
	return out, errOut
}

func TestOptInTypedRun(t *testing.T) {
	path := writeProgram(t, "let f = fn(x: f64) -> f64 { x }; let n: f64 = f(2); print(type(n), n)")
	out, errOut := assertTypedCommand(t, []string{"run", "--types", path}, "", ExitOK)
	if out != "FLOAT\n2.0\n" {
		t.Fatalf("wrong output: %q", out)
	}
	if errOut != "" {
		t.Fatal(errOut)
	}
}

func TestTypedRunRejectsBeforeEffects(t *testing.T) {
	path := writeProgram(t, "print(42); let n: i64 = \"bad\"")
	out, errOut := assertTypedCommand(t, []string{"run", "--types", path}, "", ExitFailure)
	if out != "" {
		t.Fatal("rejected code executed")
	}
	if !strings.Contains(errOut, "type error:") {
		t.Fatal(errOut)
	}
}

func TestDynamicRunRetainsTruthiness(t *testing.T) {
	path := writeProgram(t, "if (1) { print(42) }")
	out, errOut := assertTypedCommand(t, []string{"run", path}, "", ExitOK)
	if out != "42\n" {
		t.Fatalf("wrong output: %q", out)
	}
	if errOut != "" {
		t.Fatal(errOut)
	}
}

func TestOptInTypedREPLRetainsExecutedState(t *testing.T) {
	source := "let mut n: i64 = 1;\nn = 2; 1 / 0; let n = \"skip\";\nprint(n)\nn = \"bad\"\nprint(n + 1)\nexit\n"
	out, errOut := assertTypedCommand(t, []string{"repl", "--types"}, source, ExitOK)
	for _, want := range []string{"2\n()\n", "3\n()\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	for _, want := range []string{"runtime error: division by zero", "type error: cannot assign String to i64"} {
		if !strings.Contains(errOut, want) {
			t.Fatalf("missing %q in %q", want, errOut)
		}
	}
}
