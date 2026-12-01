package cli

import (
	"strings"
	"testing"
)

func TestOptInTypeCheck(t *testing.T) {
	path := writeProgram(t, "let x: i64 = 1 / 0; print(x); read_file(\"not-opened\"); x")
	code, out, errOut := invoke([]string{"check", "--types", path}, "")
	if code != ExitOK || out != "" || errOut != "" {
		t.Fatalf("typed check executed or failed: %d, %q, %q", code, out, errOut)
	}
	invalid := writeProgram(t, "print(42); let x: i64 = \"bad\"")
	code, out, errOut = invoke([]string{"check", "--types", invalid}, "")
	if code != ExitFailure || out != "" || !strings.Contains(errOut, invalid+":1:") ||
		!strings.Contains(errOut, "type error: cannot assign String to i64") {
		t.Fatalf("missing typed diagnostic: %d, %q, %q", code, out, errOut)
	}
	// The existing check command keeps its syntax-only behavior.
	code, out, errOut = invoke([]string{"check", invalid}, "")
	if code != ExitOK || out != "" || errOut != "" {
		t.Fatalf("legacy check changed: %d, %q, %q", code, out, errOut)
	}
}

func TestOptInCheckUsageAndSemanticErrors(t *testing.T) {
	for _, args := range [][]string{{"check", "--types"}, {"check", "--types", "a", "b"}} {
		code, out, errOut := invoke(args, "")
		if code != ExitUsage || out != "" || !strings.Contains(errOut, usage) {
			t.Fatalf("bad usage handling for %q: %d, %q, %q", args, code, out, errOut)
		}
	}
	path := writeProgram(t, "missing")
	code, out, errOut := invoke([]string{"check", "--types", path}, "")
	if code != ExitFailure || out != "" || !strings.Contains(errOut, "semantic error: identifier not found") {
		t.Fatalf("missing semantic diagnostic: %d, %q, %q", code, out, errOut)
	}
}
