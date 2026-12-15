package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func expectFormat(t *testing.T, status int, stdout string, args ...string) {
	t.Helper()
	code, out, diagnostic := invoke(append([]string{"fmt"}, args...), "")
	if diagnostic != "" {
		t.Fatal(diagnostic)
	}
	if code != status || out != stdout {
		t.Fatalf("%v: %d %q %q", args, code, out, diagnostic)
	}
}

func TestFormatModes(t *testing.T) {
	const raw = "let m=macro(x){x+x}\r\nprint(m( 21))"
	const pretty = "let m = macro(x) { x + x }\r\nprint(m(21))"
	a, b := writeProgram(t, raw), writeProgram(t, "42\n")
	expectFormat(t, ExitOK, pretty, a)
	expectFormat(t, ExitOK, "42\n", "--check=false", b)
	expectFormat(t, ExitFailure, a+"\n", "--check", a, b)
	patch := "--- " + a + "\n+++ " + a + "\n@@ -1 +1 @@\n-let m=macro(x){x+x}\r\n+let m = macro(x) { x + x }\r\n@@ -2 +2 @@\n-print(m( 21))\n\\ No newline at end of file\n+print(m(21))\n\\ No newline at end of file\n"
	expectFormat(t, ExitFailure, patch, "--diff", a, b)
	assertSource(t, a, raw)
	before, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	expectFormat(t, ExitOK, "", "--write", a, b)
	assertSource(t, a, pretty)
	expectFormat(t, ExitOK, "", "--diff", a, b)
	expectFormat(t, ExitOK, "", "--check", a, b)
	after, err := os.Stat(b)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("unchanged file replaced", err)
	}
}

func TestFormatTail(t *testing.T) {
	a := writeProgram(t, "1\n   ")
	expectFormat(t, ExitFailure, "--- "+a+"\n+++ "+a+"\n@@ -2 +1,0 @@\n-   \n\\ No newline at end of file\n", "--diff", a)
	if err := os.Chmod(a, 0750); err != nil {
		t.Fatal(err)
	}
	expectFormat(t, ExitOK, "", "--write", a)
	assertSource(t, a, "1\n")
	info, err := os.Stat(a)
	if err != nil || info.Mode().Perm() != 0750 {
		t.Fatal("permission change", err)
	}
}

func assertSource(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("got %q, want %q: %v", got, want, err)
	}
}

func TestFormatBatchSafety(t *testing.T) {
	first, bad := writeProgram(t, "1+2"), writeProgram(t, "let =")
	for _, args := range [][]string{{}, {"--bad"}, {"--diff", "--write", first}, {first, bad}, {"--write", first, bad}} {
		code, out, diagnostic := invoke(append([]string{"fmt"}, args...), "")
		if diagnostic == "" {
			t.Fatalf("%v: missing diagnostic", args)
		}
		if code != ExitUsage || out != "" {
			t.Fatalf("%v: %d %q %q", args, code, out, diagnostic)
		}
	}
	assertSource(t, first, "1+2")
	assertSource(t, bad, "let =")
	if code := Run([]string{"fmt", first}, Streams{Out: brokenWriter{}, Err: io.Discard}); code != ExitFailure {
		t.Fatal(code)
	}
}

func TestFormatRejectsWrite(t *testing.T) {
	first := writeProgram(t, "1+2")
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	if err := os.Symlink(first, link); err != nil {
		t.Fatal(err)
	}
	locked := putModule(t, dir, "locked.mk", "3+4")
	if err := os.Chmod(locked, 0400); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--write", link}, {"--write", dir}, {"--write", first, locked}, {"--write", first + ".missing"}, {first + ".missing"}} {
		code, out, diagnostic := invoke(append([]string{"fmt"}, args...), "")
		if diagnostic == "" {
			t.Fatalf("%v: missing diagnostic", args)
		}
		if code != ExitFailure || out != "" {
			t.Fatalf("%v: %d %q %q", args, code, out, diagnostic)
		}
	}
	assertSource(t, first, "1+2")
	assertSource(t, locked, "3+4")
}

func TestFormatConcurrentChange(t *testing.T) {
	for _, changeMode := range []bool{true, false} {
		dir := t.TempDir()
		a := putModule(t, dir, "a.mk", "1+2")
		f, code := prepareFormat(a, true, Streams{Err: io.Discard})
		if code != ExitOK {
			t.Fatal(code)
		}
		want := "42"
		if changeMode {
			want = f.before
			if err := os.Chmod(a, 0640); err != nil {
				t.Fatal(err)
			}
		} else {
			putModule(t, dir, "a.mk", want)
		}
		assertRefusedReplacement(t, f, want)
	}
}

func assertRefusedReplacement(t *testing.T, f sourceFormat, want string) {
	t.Helper()
	if err := f.replace(); err == nil || !strings.Contains(err.Error(), "file changed") {
		t.Fatal(err)
	}
	assertSource(t, f.path, want)
	if files, err := os.ReadDir(filepath.Dir(f.path)); err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
}

func TestFormatStandardModules(t *testing.T) {
	files, err := filepath.Glob("../engine/stdlib/*.mk")
	if err != nil || len(files) == 0 {
		t.Fatal("missing library", err)
	}
	expectFormat(t, ExitOK, "", append([]string{"--check"}, files...)...)
}
