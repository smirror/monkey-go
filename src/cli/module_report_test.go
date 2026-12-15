package cli

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestModuleReport(t *testing.T) {
	dir := t.TempDir()
	const base = `print("never");let private=40;fn add(n:i64){n+private};{"plus":add}`
	const lib = `let b=import("../base.mk");{"answer":b.plus(2)}`
	const main = `let a=import("lib.mk");let b=import("./lib.mk");let d=import("../base.mk");print(a.answer)`
	dep := putModule(t, dir, "base.mk", base)
	putModule(t, dir, "app/lib.mk", lib)
	file := putModule(t, dir, "app/main.mk", main)
	args := []string{"check", "--modules", "--module-root", dir, file}
	want := fmt.Sprintf(`entry "app/main.mk" sha256=%x
  import "app/lib.mk"
  import "base.mk"
module "base.mk" sha256=%x
  export "plus: fn(i64)->i64"
module "app/lib.mk" sha256=%x
  import "base.mk"
  export "answer: i64"
`, sha256.Sum256([]byte(main)), sha256.Sum256([]byte(base)), sha256.Sum256([]byte(lib)))
	checkFileCommand(t, args, want)
	checkFileCommand(t, args, want)
	if err := os.WriteFile(dep, []byte(base+"\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	next := strings.Replace(want, fmt.Sprintf("%x", sha256.Sum256([]byte(base))), fmt.Sprintf("%x", sha256.Sum256([]byte(base+"\r\n"))), 1)
	checkFileCommand(t, args, next)
}

func TestReportHandlesStandardAndShadowedImports(t *testing.T) {
	path := writeProgram(t, `let seq=import("std:seq");let import=fn(x:String){x};import("missing.mk")`)
	args := []string{"check", "--types", "--modules", path}
	code, out, errOut := invoke(args, "")
	if code != ExitOK || errOut != "" {
		t.Fatal(code, errOut)
	}
	for _, part := range []string{`import "std:seq"`, `module "std:seq"`, `export "fold: fn[T,U]`} {
		if !strings.Contains(out, part) {
			t.Fatal(out)
		}
	}
	if strings.Contains(out, "missing") || strings.Contains(out, path) {
		t.Fatal(out)
	}
}

func TestModuleReportWriteFailure(t *testing.T) {
	args := []string{"check", "--modules", writeProgram(t, "42")}
	if code := Run(args, Streams{Out: brokenWriter{}, Err: io.Discard}); code != ExitFailure {
		t.Fatal(code)
	}
}

func TestModuleReportIsAllOrNothing(t *testing.T) {
	root := t.TempDir()
	entry := putModule(t, root, "main.mk", `import("good.mk");import("lib.mk")`)
	putModule(t, root, "good.mk", `{}`)
	args := []string{"check", "--modules", "--module-root", root, entry}
	assertCheckResult(t, []string{"check", "--modules", entry}, ExitFailure, "module loading is disabled")
	assertCheckResult(t, args, ExitFailure, "not_found")
	for _, tc := range []struct{ source, message string }{
		{`import("main.mk");{}`, "cyclic module import"},
		{`{"x":1,"x":2}`, "duplicate typed module export"},
		{`let x:i64="text";{"x":x}`, "cannot assign"},
		{`import("../escape.mk");{}`, "invalid module path"},
	} {
		putModule(t, root, "lib.mk", tc.source)
		assertCheckResult(t, args, ExitFailure, tc.message)
	}
}

func TestMacroIntroducedDependency(t *testing.T) {
	dir := t.TempDir()
	main := putModule(t, dir, "main.mk", `import("lib.mk")`)
	const lib = `let load=macro(){import("leaf.mk")};let m=load();{"x":m.n}`
	putModule(t, dir, "lib.mk", lib)
	putModule(t, dir, "leaf.mk", `{"n":42}`)
	code, out, d := invoke([]string{"check", "--modules", "--module-root", dir, main}, "")
	if code != ExitOK || d != "" {
		t.Fatal(code, d)
	}
	want := fmt.Sprintf("module \"lib.mk\" sha256=%x\n  import \"leaf.mk\"\n  export \"x: i64\"\n", sha256.Sum256([]byte(lib)))
	if !strings.HasSuffix(out, want) {
		t.Fatal(out)
	}
}
