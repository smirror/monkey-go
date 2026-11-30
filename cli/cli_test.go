package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeProgram(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program file.mk")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func invoke(args []string, input string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := Run(args, Streams{In: strings.NewReader(input), Out: &out, Err: &errOut})
	return code, out.String(), errOut.String()
}

func TestRunFileWithArguments(t *testing.T) {
	source := "let twice = macro(x) { x + x }; print(twice(21), unwrap_or(args()[0], \"\"), unwrap_or(args()[1], \"\"), len(args())); 99"
	path := writeProgram(t, source)
	code, out, errOut := invoke([]string{"run", path, "日本", "two words"}, "")
	if code != ExitOK || errOut != "" {
		t.Fatalf("run failed: code=%d, stderr=%q", code, errOut)
	}
	if out != "42\n日本\ntwo words\n2\n" {
		t.Fatalf("unexpected stdout: %q", out)
	}
}

func TestCheckFileDoesNotExecute(t *testing.T) {
	path := writeProgram(t, "print(42); 1 / 0;")
	code, out, errOut := invoke([]string{"check", path}, "")
	if code != ExitOK || errOut != "" {
		t.Fatalf("check failed: %d, %q", code, errOut)
	}
	if out != "" {
		t.Fatalf("check executed program: %q", out)
	}
}

func TestFileErrorsAndExitStatus(t *testing.T) {
	for _, tc := range []struct {
		command, source, message string
		code                     int
	}{
		{"run", "let = 1", "syntax error:", ExitUsage},
		{"check", "let = 1", "syntax error:", ExitUsage},
		{"run", "let m = macro(x) { x }; m()", "macro error:", ExitUsage},
		{"check", "let m = macro(x) { x }; m()", "macro error:", ExitUsage},
		{"run", "let fail = fn() { 1 / 0 }; fail()", "runtime error: division by zero", ExitFailure},
	} {
		t.Run(tc.command+"/"+tc.message, func(t *testing.T) {
			path := writeProgram(t, tc.source)
			code, out, errOut := invoke([]string{tc.command, path}, "")
			if code != tc.code || out != "" {
				t.Fatalf("unexpected result: %d, %q", code, out)
			}
			if !strings.Contains(errOut, path+":1:") || !strings.Contains(errOut, tc.message) {
				t.Fatalf("diagnostic = %q", errOut)
			}
		})
	}
}

func TestMissingSourceFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.mk")
	code, out, errOut := invoke([]string{"run", path}, "")
	if code != ExitFailure || out != "" {
		t.Fatalf("unexpected result: %d, %q", code, out)
	}
	if !strings.Contains(errOut, "io error:") || !strings.Contains(errOut, "missing.mk") {
		t.Fatalf("missing IO diagnostic: %q", errOut)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{{"bad"}, {"run"}, {"check"}, {"check", "a", "b"}, {"repl", "a"}, {"help", "a"}} {
		code, out, errOut := invoke(args, "")
		if code != ExitUsage || out != "" {
			t.Fatalf("unexpected usage result for %q: %d, %q", args, code, out)
		}
		if !strings.Contains(errOut, usage) {
			t.Fatalf("missing usage: %q", errOut)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		code, out, errOut := invoke([]string{arg}, "")
		if code != ExitOK || errOut != "" {
			t.Fatalf("help failed: %d, %q", code, errOut)
		}
		if out != usage {
			t.Fatalf("unexpected help: %q", out)
		}
	}
}

func TestREPLCommands(t *testing.T) {
	for _, args := range [][]string{nil, {"repl"}} {
		code, out, errOut := invoke(args, "print(42)\n1 / 0\n43\nexit\n")
		if code != ExitOK {
			t.Fatalf("REPL failed: %d, %q", code, errOut)
		}
		for _, expected := range []string{"Hello ", "42\nnull\n", "43\n", "Goodbye "} {
			if !strings.Contains(out, expected) {
				t.Fatalf("missing %q from %q", expected, out)
			}
		}
		if !strings.Contains(errOut, "<repl:2>:1:3: runtime error: division by zero") {
			t.Fatalf("missing runtime diagnostic: %q", errOut)
		}
	}
	if got := username(nil); got != "user" {
		t.Fatalf("fallback username = %q", got)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

type failAfterWrites struct {
	remaining int
}

func (w *failAfterWrites) Write(p []byte) (int, error) {
	if w.remaining == 0 {
		return 0, errors.New("write failed")
	}
	w.remaining--
	return len(p), nil
}

func TestOutputFailures(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"repl"}, {"run", writeProgram(t, "print(1)")}} {
		var errOut bytes.Buffer
		code := Run(args, Streams{In: strings.NewReader("exit\n"), Out: brokenWriter{}, Err: &errOut})
		if code != ExitFailure {
			t.Fatalf("output failure returned %d for %q", code, args)
		}
		if !strings.Contains(errOut.String(), "io error:") {
			t.Fatalf("missing IO error: %q", errOut.String())
		}
	}
}

func TestDiagnosticWriterFailure(t *testing.T) {
	code := Run([]string{"run", writeProgram(t, "1 / 0")}, Streams{
		In: strings.NewReader(""), Out: io.Discard, Err: brokenWriter{},
	})
	if code != ExitFailure {
		t.Fatalf("diagnostic write failure returned %d", code)
	}
}

func TestREPLInputAndFarewellFailures(t *testing.T) {
	var errOut bytes.Buffer
	code := Run(nil, Streams{In: brokenReader{}, Out: io.Discard, Err: &errOut})
	if code != ExitFailure || !strings.Contains(errOut.String(), "read failed") {
		t.Fatalf("input failure: %d, %q", code, errOut.String())
	}
	errOut.Reset()
	code = Run(nil, Streams{In: strings.NewReader("exit\n"), Out: &failAfterWrites{remaining: 2}, Err: &errOut})
	if code != ExitFailure || !strings.Contains(errOut.String(), "write failed") {
		t.Fatalf("farewell failure: %d, %q", code, errOut.String())
	}
}
