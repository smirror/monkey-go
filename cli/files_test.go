package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunFileWithExplicitGrant(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input.txt"), []byte("日本"), 0600); err != nil {
		t.Fatal(err)
	}
	source := "print(read_file(\"input.txt\")); print(write_file(\"output.txt\", args()[0])); print(read_file(\"output.txt\"))"
	program := writeProgram(t, source)
	code, out, errOut := invoke([]string{"run", "--fs-root", dir, "--fs-write", program, "hello"}, "")
	checkFileCommand(t, code, out, errOut, "Ok(日本)\nOk(5)\nOk(hello)\n")
	got, err := os.ReadFile(filepath.Join(dir, "output.txt"))
	if err != nil || string(got) != "hello" {
		t.Fatalf("unexpected output file: %q, %v", got, err)
	}
}

func checkFileCommand(t *testing.T, code int, out, errOut, want string) {
	t.Helper()
	if code != ExitOK || errOut != "" {
		t.Fatalf("run failed: %d, %q", code, errOut)
	}
	if out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunFileWithoutGrantOrWriteGrant(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input.txt"), []byte("text"), 0600); err != nil {
		t.Fatal(err)
	}
	program := writeProgram(t, "print(read_file(\"input.txt\")); print(write_file(\"input.txt\", \"changed\"))")
	code, out, errOut := invoke([]string{"run", program}, "")
	checkFileCommand(t, code, out, errOut, "Err(permission_denied)\nErr(permission_denied)\n")
	code, out, errOut = invoke([]string{"run", "--fs-root", dir, program}, "")
	checkFileCommand(t, code, out, errOut, "Ok(text)\nErr(permission_denied)\n")
	got, err := os.ReadFile(filepath.Join(dir, "input.txt"))
	if err != nil || string(got) != "text" {
		t.Fatalf("read-only file was changed: %q, %v", got, err)
	}
}

func TestRunFileGrantFlags(t *testing.T) {
	program := writeProgram(t, "print(1)")
	for _, args := range [][]string{
		{"run", "--fs-write", program},
		{"run", "--unknown", program},
		{"run", "--fs-root"},
	} {
		code, out, errOut := invoke(args, "")
		if code != ExitUsage || out != "" {
			t.Fatalf("invalid grant accepted: %d, %q", code, out)
		}
		if !strings.Contains(errOut, usage) {
			t.Fatalf("missing usage diagnostic: %q", errOut)
		}
	}
	missing := filepath.Join(t.TempDir(), "missing")
	code, out, errOut := invoke([]string{"run", "--fs-root", missing, program}, "")
	if code != ExitFailure || out != "" {
		t.Fatalf("invalid root accepted: %d, %q", code, out)
	}
	if !strings.Contains(errOut, "io error:") {
		t.Fatalf("missing root diagnostic: %q", errOut)
	}
}

func TestProgramArgumentsAreNotGrantFlags(t *testing.T) {
	program := writeProgram(t, "print(args()[0]); print(read_file(\"file\"))")
	code, out, errOut := invoke([]string{"run", program, "--fs-write"}, "")
	checkFileCommand(t, code, out, errOut, "--fs-write\nErr(permission_denied)\n")
}
