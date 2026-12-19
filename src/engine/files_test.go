package engine

import (
	"monkey-go/src/fileio"
	"os"
	"path/filepath"
	"testing"
)

func TestSessionFileAccessIsolation(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	session := NewSession(Options{Files: fileio.Access{Root: root, Read: true, Write: true}})
	denied := NewSession(Options{})
	assertValue(t, session.Execute("setup.mk", "let save = fn(text) { write_file(\"data\", text) }; save(\"日本\")"), "Ok(6)")
	assertValue(t, session.Execute("alias.mk", `writeFile("data", "日本"); readFile("data")`), "Ok(日本)")
	assertValue(t, denied.Execute("alias.mk", `(readFile("data"), writeFile("data", "bad"))`), "(Err(permission_denied), Err(permission_denied))")
	assertValue(t, session.Execute("read.mk", "read_file(\"data\")"), "Ok(日本)")
	assertValue(t, denied.Execute("denied.mk", "read_file(\"data\")"), "Err(permission_denied)")
	assertValue(t, denied.Execute("denied.mk", "write_file(\"data\", \"bad\")"), "Err(permission_denied)")
	assertValue(t, session.Execute("read.mk", "let r = read_file(\"absent\"); if (r.isOk()) { \"unexpected\" } else { r.errorValue().unwrapOr(\"unknown\") }"), "not_found")
	if got, err := os.ReadFile(filepath.Join(dir, "data")); err != nil || string(got) != "日本" {
		t.Fatalf("file changed across sessions: %q, %v", got, err)
	}
}

func TestCheckDoesNotAccessFiles(t *testing.T) {
	if reports := Check("check.mk", "write_file(\"data\", \"x\"); read_file(\"data\")"); len(reports) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", reports)
	}
}
