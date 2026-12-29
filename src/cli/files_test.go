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
	checkFileCommand(t, []string{"run", "--fs-root", dir, "--fs-write", program, "hello"}, "Ok(日本)\nOk(5)\nOk(hello)\n")
	got, err := os.ReadFile(filepath.Join(dir, "output.txt"))
	if err != nil || string(got) != "hello" {
		t.Fatalf("unexpected output file: %q, %v", got, err)
	}
}

func checkFileCommand(t *testing.T, args []string, want string) {
	t.Helper()
	code, out, errOut := invoke(args, "")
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
	checkFileCommand(t, []string{"run", program}, "Err(permission_denied)\nErr(permission_denied)\n")
	checkFileCommand(t, []string{"run", "--fs-root", dir, program}, "Ok(text)\nErr(permission_denied)\n")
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
	checkFileCommand(t, []string{"run", program, "--fs-write"}, "--fs-write\nErr(permission_denied)\n")
}

func TestStandardFileRoundTrip(t *testing.T) {
	const src = `let fs=import("std:fs")
let bytes=import("std:bytes")
fn go()->Result<String,String>{
    let raw=fs.readBytes("input.bin")?
    let mut next=raw
    next[0]=42
    fs.writeBytes("output.bin",next)?
    print(raw,next,read_file("input.bin"))
    bytes.sha256(fs.readBytes("output.bin")?)
}
print(go())`
	for _, flag := range []string{"--types", "--engine=vm"} {
		root := t.TempDir()
		path := putModule(t, root, "case.mk", src)
		input := putModule(t, root, "input.bin", "\x00\xff\x80")
		denied := "Err(permission_denied)\n"
		checkFileCommand(t, []string{"run", flag, "--module-root", root, path}, denied)
		checkFileCommand(t, []string{"run", flag, "--fs-root", root, path}, denied)
		if _, err := os.Stat(filepath.Join(root, "output.bin")); !os.IsNotExist(err) {
			t.Fatal("unexpected output", err)
		}
		checkFileCommand(t, []string{"run", flag, "--fs-root", root, "--fs-write", path}, "[0, 255, 128]\n[42, 255, 128]\nErr(invalid_utf8)\nOk(0d0bec45c41c0c7e86df7816172b1129e96cab871a6607aafad08f89316ebca3)\n")
		assertSource(t, input, "\x00\xff\x80")
		assertSource(t, filepath.Join(root, "output.bin"), "*\xff\x80")
	}
}

func TestStandardFilesInIsolatedTests(t *testing.T) {
	dir := t.TempDir()
	original := putModule(t, dir, "case.bin", "original")
	program := writeProgram(t, `let fs=import("std:fs")
let t=import("std:test")
fn test_write()->Result<Unit,String>{
    let data:Array<u8>=[0,255]
    t.equal(fs.writeBytes("case.bin",data)?,2)?
    t.equal(fs.readBytes("case.bin")?,data)
}
fn test_empty(){fs.readBytes("case.bin")==err("not_found")}`)
	testBoth(t, ExitOK, "--fs-root", dir, "--fs-write", program)
	assertSource(t, original, "original")
}
