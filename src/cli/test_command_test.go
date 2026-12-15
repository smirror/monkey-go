package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testBoth(t *testing.T, status int, args ...string) (string, string) {
	t.Helper()
	cmd := append([]string{"test"}, args...)
	code, out, errOut := invoke(cmd, "unavailable\n")
	if code != status {
		t.Fatalf("%v: got %d, want %d\n%s%s", args, code, status, out, errOut)
	}
	vmCode, vmOut, vmErr := invoke(append([]string{"test", "--engine=vm"}, args...), "")
	if vmCode != code || vmOut != out {
		t.Fatalf("VM %d %q, interp %d %q", vmCode, vmOut, code, out)
	}
	if vmErr != errOut {
		t.Fatalf("diagnostics: VM %q, interp %q", vmErr, errOut)
	}
	return out, errOut
}

func TestDiscoverAndRun(t *testing.T) {
	dir := t.TempDir()
	a := putModule(t, dir, "a_test.mk", `let t=import("std:test")
let mut n=0
print("hidden")
fn test_z() -> Result[Unit,String] {
    n+=1
    t.equal(n,1)?
    t.assert(args().len()==0,"argument leak")
}
fn test_a(){n+=1;n==1 && input()==ok(none())}
let test_named=fn(){true}
fn helper(){fn test_nested(){false};test_nested()}`)
	b := putModule(t, dir, "z_test.mk", "fn test_a(){true}")
	putModule(t, dir, "skip.mk", "@")
	putModule(t, dir, "sub/x_test.mk", "@")
	out, d := testBoth(t, ExitOK, b, dir, a)
	want := fmt.Sprintf("ok %q:4:4 test_z\nok %q:9:4 test_a\nok %q:10:5 test_named\nok %q:1:4 test_a\n", a, a, a, b)
	if out != want || d != "" {
		t.Fatalf("%q, %q", out, d)
	}
}

func TestRunnerFailuresContinue(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "a_test.mk", `let t=import("std:test")
fn test_false(){false}
fn test_err(){t.assert(false,"bad\nFAIL forged")}
fn test_unequal(){t.equal([1],[2])}
fn test_divide(){1/0==42}
fn test_pass(){true}`)
	putModule(t, dir, "b_test.mk", "fn test_next(){true}")
	out, d := testBoth(t, ExitFailure, dir)
	if strings.Count(out, "FAIL ") != 4 || strings.Count(out, "ok ") != 2 {
		t.Fatal(out)
	}
	for _, want := range []string{"test error: returned false", "bad\\nFAIL forged", "test error: values differ", ":5:19: runtime error: division by zero"} {
		if !strings.Contains(d, want) {
			t.Fatalf("want %q, got %q", want, d)
		}
	}
}

func TestRunnerDiscoveryRejections(t *testing.T) {
	for _, tc := range []struct{ src, reason string }{
		{"fn helper(){true}", "no test_ functions"},
		{"fn test_(){true}", "immutable test_name"},
		{"fn test_a(x:i64){true}", "immutable test_name"},
		{"let test_data=42", "immutable test_name"},
		{"fn test_a(){42}", "immutable test_name"},
		{"fn test_a()->Result[i64,String]{ok(42)}", "immutable test_name"},
		{"let mut test_a=fn(){true}", "immutable test_name"},
		{"fn test_a(){false};fn test_a(){true}", "duplicate test name"},
		{"fn test_a(){false};let (test_a,n)=(fn(){true},2)", "duplicate test name"},
		{"fn test_a(){unknown}", "identifier not found"},
		{"fn test_a(x:){true}", "syntax error"},
		{"return true;fn test_a(){false}", "identifier not found"},
		{"fn test_a(){false};return true", "returned false"},
		{"fn test_a(){false};macro test_a(){true}", "returned false"},
		{"1/0;fn test_a(){true}", "runtime error"},
	} {
		out, d := testBoth(t, ExitFailure, writeProgram(t, tc.src))
		if !strings.HasPrefix(out, "FAIL ") || !strings.Contains(d, tc.reason) {
			t.Fatalf("%s: %q %q", tc.src, out, d)
		}
	}
}

func TestExpectedDiagnostics(t *testing.T) {
	for _, src := range []string{
		"// expect-error syntax illegal token \"@\"\n@",
		"// expect-error macro macro add expects 1 arguments, got 0\rmacro add(x){x};add()",
		"// expect-error semantic identifier not found: missing\r\nmissing",
		"// expect-error type cannot assign String to i64\nlet x:i64=\"a\"",
		"// expect-error runtime division by zero\n1/0",
	} {
		out, d := testBoth(t, ExitOK, writeProgram(t, src))
		if d != "" || !strings.Contains(out, ":2:") {
			t.Fatal(out, d)
		}
	}
	for _, src := range []string{
		"// expect-error\n1", "// expect-error typo x\n1",
		"// expect-error type division by zero\n1/0",
		"// expect-error runtime division by zero\n1/2",
		"// expect-error runtime division by\n1/0",
		"// expect-error syntax illegal token \"@\"\n@; @",
	} {
		out, d := testBoth(t, ExitFailure, writeProgram(t, src))
		if !strings.Contains(out, "expect-error") || d == "" {
			t.Fatal(out, d)
		}
	}
}

func TestRunnerDiscoveryPaths(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link_test.mk")
	if err := os.Symlink(writeProgram(t, "fn test_x(){true}"), link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{link, dir, filepath.Join(dir, "missing")} {
		_, d := testBoth(t, ExitFailure, path)
		if !strings.Contains(d, "io error") {
			t.Fatal(d)
		}
	}
}

func TestRunnerUsage(t *testing.T) {
	dir := t.TempDir()
	for _, flags := range [][]string{{}, {"--fs-write", dir}, {"--types=false", dir}, {"--engine=bad", dir}} {
		code, _, d := invoke(append([]string{"test"}, flags...), "")
		if code != ExitUsage || !strings.Contains(d, usage) {
			t.Fatal(flags, code, d)
		}
	}
	good := writeProgram(t, "fn test_x(){true}")
	if code := Run([]string{"test", good}, Streams{Out: brokenWriter{}, Err: io.Discard}); code != ExitFailure {
		t.Fatal(code)
	}
}

func TestRunnerPermissions(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", `let mut n=0;fn count(){n+=1;n};{"count":count}`)
	a := putModule(t, dir, "case.mk", `let lib=import("lib.mk")
fn test_first(){lib.count()==1 && read_file("lib.mk")==err("permission_denied")}
fn test_again(){lib.count()==1 && write_file("log","x")==err("permission_denied")}`)
	testBoth(t, ExitOK, "--module-root", dir, a)
	testBoth(t, ExitFailure, "--fs-root", dir, a)
	testBoth(t, ExitFailure, "--module-root", t.TempDir(), a)
	putModule(t, dir, "fixture", "seed")
	read := writeProgram(t, `fn test_read(){read_file("fixture")==ok("seed") && write_file("fixture","x")==err("permission_denied")}`)
	testBoth(t, ExitOK, "--fs-root", dir, read)
	assertSource(t, filepath.Join(dir, "fixture"), "seed")
}

func TestRunnerWriteIsolation(t *testing.T) {
	root := t.TempDir()
	original := putModule(t, root, "state", "seed")
	source := `fn isolated(){
    read_file("state")==err("not_found") && write_file("state","ok")==ok(2) && read_file("state")==ok("ok")
}
fn test_a(){isolated()}
fn test_b(){isolated() && !write_file("../state","bad").isOk()}`
	for _, src := range []string{source, "// expect-error runtime division by zero\nwrite_file(\"state\",\"changed\");1/0"} {
		testBoth(t, ExitOK, "--fs-root", root, "--fs-write", writeProgram(t, src))
	}
	testBoth(t, ExitFailure, "--fs-root", root, "--fs-write", writeProgram(t, `fn test_x(){write_file("state","bad");false}`))
	assertSource(t, original, "seed")
	if files, err := os.ReadDir(root); err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
}

func TestLibrarySuite(t *testing.T) {
	out, d := testBoth(t, ExitOK, "../engine/stdlib")
	if d != "" || !strings.Contains(out, "test_json") {
		t.Fatal(out, d)
	}
}
