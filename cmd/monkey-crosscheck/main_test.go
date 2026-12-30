package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func invoke(t *testing.T, args []string, code int) string {
	t.Helper()
	var out, diagnostics strings.Builder
	if got := run(args, &out, &diagnostics); got != code {
		t.Fatalf("exit %d, want %d: %s %s", got, code, out.String(), diagnostics.String())
	}
	if code != 0 && out.Len() != 0 {
		t.Fatalf("unexpected success output %q", out.String())
	}
	return out.String() + diagnostics.String()
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"--unknown"}, {"source.mk"}, {"--function", "f", "--timeout", "0", "source.mk"}} {
		invoke(t, args, 2)
	}
	invoke(t, []string{"--help"}, 0)
}

func TestInputErrors(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	path := filepath.Join(dir, "source.mk")
	args := []string{"--function", "f", path}
	invoke(t, args, 1)
	for _, tc := range []struct{ src, want string }{
		{"let = 1", "static analysis"},
		{"fn g(){true}", "immutable function"},
		{"fn f(){true}", "Z3 failed"},
	} {
		if err := os.WriteFile(path, []byte(tc.src), 0600); err != nil {
			t.Fatal(err)
		}
		if got := invoke(t, args, 1); !strings.Contains(got, tc.want) {
			t.Errorf("%s: %s", tc.src, got)
		}
	}
}

// Simulate solver responses, including a lie. Real Z3 runs in src/verify.
func TestCommandResults(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires /bin/sh")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	const solver = "#!/bin/sh\nwhile read -r line; do :; done\necho \"$ANSWER\"\n"
	if err := os.WriteFile(filepath.Join(dir, "z3"), []byte(solver), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "source.mk")
	for _, tc := range []struct {
		src, answer string
		code        int
		want        string
	}{
		{"fn f(x:u8){x==x}", "unsat", 0, "f: verified (cross-checked 256 assignments)"},
		{"fn f(){false}", "sat", 1, "f: failed (cross-checked 1 assignments)"},
		{"fn f(){false}", "unsat", 1, "solver mismatch"},
		{"fn f(x:i64){x==x}", "unsat", 1, "unsupported input"},
		{"fn f(){true}", "unknown", 1, "inconclusive"},
	} {
		t.Setenv("ANSWER", tc.answer)
		if err := os.WriteFile(path, []byte(tc.src), 0600); err != nil {
			t.Fatal(err)
		}
		got := invoke(t, []string{"--function", "f", "--prove", path}, tc.code)
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: %s", tc.src, got)
		}
	}
}
