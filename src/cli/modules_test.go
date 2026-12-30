package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func putModule(t *testing.T, dir, name, source string) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStandardLibraryWithoutFileGrants(t *testing.T) {
	const source = `import std.seq as s;print(s.fold(range(4).iter(),0,fn(a,n){a+n}));print(read_file("seq.mk"))`
	main := putModule(t, t.TempDir(), "main.mk", source)
	checkFileCommand(t, []string{"check", "--types", main}, "")
	for _, flag := range []string{"--types", "--engine=vm"} {
		checkFileCommand(t, []string{"run", flag, main}, "6\nErr(permission_denied)\n")
		input := `import std.option as opt
opt.andThen(some(21),fn(x){some(x*2)})
import std.option as other;opt==other
exit
`
		out, reports := assertTypedCommand(t, []string{"repl", flag}, input, ExitOK)
		if reports != "" || !strings.Contains(out, ">> Some(42)\n>> true\n") {
			t.Fatalf("%s: %s %s", flag, out, reports)
		}
	}
	checkModuleFailure(t, []string{"run", main}, "standard modules require static checking")
}

func TestStandardDataFormatsWithoutFileGrants(t *testing.T) {
	const source = `import std.csv as csv
import std.json as json
import std.bytes as bytes
fn digest(text:String)->Result<String,String> {
    let rows=csv.decode(text)?
    let data=rows.map(fn(row){json.Value.List(row.map(fn(cell){json.Value.Text(cell)}))})
    let encoded=json.encode(json.Value.List(data))?
    bytes.sha256(bytes.encodeUTF8(encoded)?)
}
print(digest("id,name\r\n01,\"Lima, Perú\"\r\n"))
print(read_file("main.mk"))`
	main := putModule(t, t.TempDir(), "main.mk", source)
	checkFileCommand(t, []string{"check", "--types", main}, "")
	for _, flag := range []string{"--types", "--engine=vm"} {
		checkFileCommand(t, []string{"run", flag, main}, "Ok(def3179db9d5b64b4adbea738253bca4328d053b1268df013d567be9872217c6)\nErr(permission_denied)\n")
	}
}

func TestRunModuleProject(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "common.mk", "let n = 40; {\"n\": n}")
	putModule(t, dir, "app/lib.mk", "import \"../common.mk\" as m; {\"add\": fn(x) { m[\"n\"] + x }}")
	main := putModule(t, dir, "app/main.mk", "import lib as m; print(m[\"add\"](2)); print(read_file(\"common.mk\"))")
	checkFileCommand(t, []string{"run", "--module-root", dir, main}, "42\nErr(permission_denied)\n")
	checkModuleFailure(t, []string{"run", main}, "module loading is disabled")
}

func TestModuleAndDataGrantsAreIndependent(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", "{\"v\": 42}")
	main := putModule(t, dir, "main.mk", "import lib as m; print(m[\"v\"]); print(read_file(\"lib.mk\").isOk())")
	checkModuleFailure(t, []string{"run", "--fs-root", dir, main}, "module loading is disabled")
	checkFileCommand(t, []string{"run", "--module-root", dir, "--fs-root", dir, main}, "42\ntrue\n")
}

func checkModuleFailure(t *testing.T, args []string, message string) {
	t.Helper()
	code, _, errOut := invoke(args, "")
	if code != ExitFailure {
		t.Fatalf("expected module failure, got %d: %s", code, errOut)
	}
	if !strings.Contains(errOut, message) {
		t.Fatalf("missing %q in diagnostic %q", message, errOut)
	}
}

func TestModuleRootRejectsOutsideEntry(t *testing.T) {
	dir := t.TempDir()
	main := putModule(t, t.TempDir(), "main.mk", "42")
	checkModuleFailure(t, []string{"run", "--module-root", dir, main}, "source file must be inside the module root")
}

func TestModuleRootRejectsOutsideSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := putModule(t, t.TempDir(), "secret.mk", "{\"secret\": 42}")
	if err := os.Symlink(outside, filepath.Join(dir, "escape.mk")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	main := putModule(t, dir, "main.mk", "import escape as m;")
	checkModuleFailure(t, []string{"run", "--module-root", dir, main}, "cannot import escape.mk:")
}

func TestREPLModuleRootAndCache(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", "print(\"initialized\"); {\"n\": 42}")
	code, out, errOut := invoke([]string{"repl", "--module-root", dir}, "import lib as m\nimport \"./lib.mk\" as other; other == m\nm[\"n\"]\nexit\n")
	if code != ExitOK || errOut != "" {
		t.Fatalf("REPL failed: %d, %q", code, errOut)
	}
	if strings.Count(out, "initialized\n") != 1 {
		t.Fatalf("module initialized more than once: %q", out)
	}
	if !strings.Contains(out, ">> true\n>> 42\n") {
		t.Fatalf("module cache not retained: %q", out)
	}
}

func TestModuleRootFlags(t *testing.T) {
	for _, args := range [][]string{{"repl", "--module-root"}, {"run", "--module-root"}, {"repl", "--bad"}} {
		code, _, errOut := invoke(args, "")
		if code != ExitUsage || !strings.Contains(errOut, usage) {
			t.Fatalf("unexpected grant flag result: %d, %q", code, errOut)
		}
	}
	main := putModule(t, t.TempDir(), "main.mk", "42")
	missing := filepath.Join(filepath.Dir(main), "missing")
	checkModuleFailure(t, []string{"repl", "--module-root", missing}, "io error:")
	checkModuleFailure(t, []string{"run", "--module-root", missing, main}, "io error:")
}
