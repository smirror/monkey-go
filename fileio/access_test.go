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

type fileAssertions struct {
	t      *testing.T
	access Access
}

func checkFiles(t *testing.T, access Access) fileAssertions {
	return fileAssertions{t: t, access: access}
}

func (a fileAssertions) read(path, want string, failure Failure) {
	a.t.Helper()
	got, err := a.access.ReadText(path)
	if got != want || err != failure {
		a.t.Fatalf("read %q = %q, %q; want %q, %q", path, got, err, want, failure)
	}
}

func (a fileAssertions) write(path, text string, want int, failure Failure) {
	a.t.Helper()
	n, err := a.access.WriteText(path, text)
	if n != want || err != failure {
		a.t.Fatalf("write %q = %d, %q; want %d, %q", path, n, err, want, failure)
	}
}

func TestFileGrantsAreIndependent(t *testing.T) {
	dir, root := testRoot(t)
	putFile(t, filepath.Join(dir, "data"), "initial")
	for _, grant := range []Access{{}, {Root: root}, {Read: true, Write: true}} {
		checkFiles(t, grant).read("data", "", Denied)
		checkFiles(t, grant).write("data", "modified", 0, Denied)
	}
	readOnly := Access{Root: root, Read: true}
	checkFiles(t, readOnly).read("data", "initial", "")
	checkFiles(t, readOnly).write("data", "modified", 0, Denied)
	writeOnly := Access{Root: root, Write: true}
	checkFiles(t, writeOnly).read("data", "", Denied)
	checkFiles(t, writeOnly).write("data", "modified", 8, "")
	checkFiles(t, readOnly).read("data", "modified", "")
}

func TestTextReadAndReplacement(t *testing.T) {
	dir, root := testRoot(t)
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	text := "日本語\r\nhello\n"
	checkFiles(t, grant).write("sub/文.txt", text, len(text), "")
	checkFiles(t, grant).read("sub/文.txt", text, "")
	checkFiles(t, grant).write("sub/文.txt", "短", len("短"), "")
	checkFiles(t, grant).read("sub/文.txt", "短", "")
	checkFiles(t, grant).write("sub/文.txt", "", 0, "")
	checkFiles(t, grant).read("sub/文.txt", "", "")
}

func TestMissingAndNonRegularFiles(t *testing.T) {
	dir, root := testRoot(t)
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	checkFiles(t, grant).read("absent", "", NotFound)
	checkFiles(t, grant).write("absent/child", "x", 0, NotFound)
	checkFiles(t, grant).read("sub", "", NotRegular)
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
		checkFiles(t, grant).read(path, "", InvalidPath)
		checkFiles(t, grant).write(path, "x", 0, InvalidPath)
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
	checkFiles(t, grant).read("link", "inside", "")
	checkFiles(t, grant).write("link", "new", 3, "")
	checkFiles(t, grant).read("target", "new", "")
}

func TestInvalidUTF8AndWriteValidation(t *testing.T) {
	dir, root := testRoot(t)
	putFile(t, filepath.Join(dir, "bad"), "\xff")
	putFile(t, filepath.Join(dir, "good"), "preserve")
	grant := Access{Root: root, Read: true, Write: true}
	checkFiles(t, grant).read("bad", "", InvalidUTF8)
	checkFiles(t, grant).write("good", "\xff", 0, InvalidUTF8)
	checkFiles(t, grant).read("good", "preserve", "")
}

func TestTextSizeLimit(t *testing.T) {
	dir, root := testRoot(t)
	path := filepath.Join(dir, "large")
	putFile(t, path, "x")
	if err := os.Truncate(path, MaxTextBytes+1); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	checkFiles(t, grant).read("large", "", TooLarge)
	checkFiles(t, grant).write("new", strings.Repeat("a", MaxTextBytes+1), 0, TooLarge)
	checkFiles(t, grant).read("new", "", NotFound)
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
	checkFiles(t, grant).read("data", "", IOFailure)
	checkFiles(t, grant).write("data", "x", 0, IOFailure)
}
