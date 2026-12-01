package fileio

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testRoot(t *testing.T) (string, *os.Root) {
	t.Helper()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return dir, root
}

func putFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func checkRead(t *testing.T, access Access, path, want string, failure Failure) {
	t.Helper()
	got, err := access.ReadText(path)
	if got != want || err != failure {
		t.Fatalf("read %q = %q, %q; want %q, %q", path, got, err, want, failure)
	}
}

func checkWrite(t *testing.T, access Access, path, text string, want int, failure Failure) {
	t.Helper()
	n, err := access.WriteText(path, text)
	if n != want || err != failure {
		t.Fatalf("write %q = %d, %q; want %d, %q", path, n, err, want, failure)
	}
}

func TestFileGrantsAreIndependent(t *testing.T) {
	dir, root := testRoot(t)
	putFile(t, filepath.Join(dir, "data"), "initial")
	for _, grant := range []Access{{}, {Root: root}, {Read: true, Write: true}} {
		checkRead(t, grant, "data", "", Denied)
		checkWrite(t, grant, "data", "modified", 0, Denied)
	}
	readOnly := Access{Root: root, Read: true}
	checkRead(t, readOnly, "data", "initial", "")
	checkWrite(t, readOnly, "data", "modified", 0, Denied)
	writeOnly := Access{Root: root, Write: true}
	checkRead(t, writeOnly, "data", "", Denied)
	checkWrite(t, writeOnly, "data", "modified", 8, "")
	checkRead(t, readOnly, "data", "modified", "")
}

func TestTextReadAndReplacement(t *testing.T) {
	dir, root := testRoot(t)
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	text := "日本語\r\nhello\n"
	checkWrite(t, grant, "sub/文.txt", text, len(text), "")
	checkRead(t, grant, "sub/文.txt", text, "")
	checkWrite(t, grant, "sub/文.txt", "短", len("短"), "")
	checkRead(t, grant, "sub/文.txt", "短", "")
	checkWrite(t, grant, "sub/文.txt", "", 0, "")
	checkRead(t, grant, "sub/文.txt", "", "")
}

func TestMissingAndNonRegularFiles(t *testing.T) {
	dir, root := testRoot(t)
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	checkRead(t, grant, "absent", "", NotFound)
	checkWrite(t, grant, "absent/child", "x", 0, NotFound)
	checkRead(t, grant, "sub", "", NotRegular)
	// Opening a directory for writing may be rejected by the OS before Stat.
	if _, failure := grant.WriteText("sub", "x"); failure == "" {
		t.Fatal("write to a directory succeeded")
	}
}

func TestInvalidPaths(t *testing.T) {
	_, root := testRoot(t)
	grant := Access{Root: root, Read: true, Write: true}
	for _, path := range []string{
		"", ".", "..", "../secret", "a/../secret", "a/./b", "/tmp/data",
		"a//b", "a/", "a\\b", "a\x00b", "\xff",
	} {
		checkRead(t, grant, path, "", InvalidPath)
		checkWrite(t, grant, path, "x", 0, InvalidPath)
	}
}

func TestSymlinkCannotEscapeRoot(t *testing.T) {
	dir, root := testRoot(t)
	outside := filepath.Join(t.TempDir(), "outside")
	putFile(t, outside, "secret")
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	if got, failure := grant.ReadText("escape"); failure == "" || got != "" {
		t.Fatalf("read escaped root: %q, %q", got, failure)
	}
	if _, failure := grant.WriteText("escape", "changed"); failure == "" {
		t.Fatal("write escaped root")
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "secret" {
		t.Fatalf("outside file changed: %q, %v", got, err)
	}
}

func TestSymlinkInsideRoot(t *testing.T) {
	dir, root := testRoot(t)
	putFile(t, filepath.Join(dir, "target"), "inside")
	if err := os.Symlink("target", filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	checkRead(t, grant, "link", "inside", "")
	checkWrite(t, grant, "link", "new", 3, "")
	checkRead(t, grant, "target", "new", "")
}

func TestInvalidUTF8AndWriteValidation(t *testing.T) {
	dir, root := testRoot(t)
	putFile(t, filepath.Join(dir, "bad"), "\xff")
	putFile(t, filepath.Join(dir, "good"), "preserve")
	grant := Access{Root: root, Read: true, Write: true}
	checkRead(t, grant, "bad", "", InvalidUTF8)
	checkWrite(t, grant, "good", "\xff", 0, InvalidUTF8)
	checkRead(t, grant, "good", "preserve", "")
}

func TestTextSizeLimit(t *testing.T) {
	dir, root := testRoot(t)
	path := filepath.Join(dir, "large")
	putFile(t, path, "x")
	if err := os.Truncate(path, MaxTextBytes+1); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	checkRead(t, grant, "large", "", TooLarge)
	checkWrite(t, grant, "new", strings.Repeat("a", MaxTextBytes+1), 0, TooLarge)
	checkRead(t, grant, "new", "", NotFound)
}

func TestFailureCodesDoNotExposeHostDetails(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want Failure
	}{
		{nil, ""},
		{&fs.PathError{Op: "open", Path: "/secret", Err: fs.ErrNotExist}, NotFound},
		{&fs.PathError{Op: "open", Path: "/secret", Err: fs.ErrPermission}, Denied},
		{fs.ErrInvalid, InvalidPath},
		{errors.New("/secret"), IOFailure},
	} {
		if got := failureCode(tc.err); got != tc.want {
			t.Fatalf("failureCode(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}

func TestClosedRoot(t *testing.T) {
	_, root := testRoot(t)
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	checkRead(t, grant, "data", "", IOFailure)
	checkWrite(t, grant, "data", "x", 0, IOFailure)
}
