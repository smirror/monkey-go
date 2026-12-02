package cli

import (
	"strings"
	"testing"
)

func assertCheckResult(t *testing.T, args []string, wantCode int, diagnostics ...string) {
	t.Helper()
	code, out, errOut := invoke(args, "")
	if code != wantCode {
		t.Fatalf("check %q: exit=%d, want %d; stderr=%q", args, code, wantCode, errOut)
	}
	if out != "" {
		t.Fatalf("check executed program: %q", out)
	}
	if len(diagnostics) == 0 && errOut != "" {
		t.Fatalf("unexpected diagnostic: %q", errOut)
	}
	for _, want := range diagnostics {
		if !strings.Contains(errOut, want) {
			t.Fatalf("missing diagnostic %q: %q", want, errOut)
		}
	}
}

func TestOptInTypeCheckDoesNotExecute(t *testing.T) {
	path := writeProgram(t, "let x: i64 = 1 / 0; print(x); read_file(\"not-opened\"); x")
	assertCheckResult(t, []string{"check", "--types", path}, ExitOK)
}

func TestOptInTypeCheckReportsTypeErrors(t *testing.T) {
	path := writeProgram(t, "print(42); let x: i64 = \"bad\"")
	assertCheckResult(t, []string{"check", "--types", path}, ExitFailure,
		path+":1:", "type error: cannot assign String to i64")
}

func TestLegacyCheckRemainsSyntaxOnly(t *testing.T) {
	path := writeProgram(t, "print(42); let x: i64 = \"bad\"")
	assertCheckResult(t, []string{"check", path}, ExitOK)
}

func TestOptInCheckUsage(t *testing.T) {
	for _, args := range [][]string{{"check", "--types"}, {"check", "--types", "a", "b"}} {
		assertCheckResult(t, args, ExitUsage, usage)
	}
}

func TestOptInCheckSemanticErrors(t *testing.T) {
	path := writeProgram(t, "missing")
	assertCheckResult(t, []string{"check", "--types", path}, ExitFailure,
		"semantic error: identifier not found")
}

func TestOptInCheckSyntaxErrors(t *testing.T) {
	path := writeProgram(t, "let = 1")
	assertCheckResult(t, []string{"check", "--types", path}, ExitUsage,
		"syntax error:")
}
