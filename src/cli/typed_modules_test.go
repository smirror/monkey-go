package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckTypedModulesWithoutExecuting(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", `print("init"); fn add(x:i64){x+40}; {"add":add}`)
	main := putModule(t, dir, "main.mk", `import lib as m; print(m.add(2))`)
	code, out, errOut := invoke([]string{"check", "--types", "--module-root", dir, main}, "")
	if code != ExitOK || out != "" || errOut != "" {
		t.Fatalf("check: %d %q %q", code, out, errOut)
	}
	checkFileCommand(t, []string{"run", "--types", "--module-root", dir, main}, "init\n42\n")
	bad := putModule(t, dir, "bad.mk", `import lib as m; print(m.add("bad"))`)
	code, out, errOut = invoke([]string{"check", "--module-root", dir, "--types", bad}, "")
	if code != ExitFailure || out != "" || !strings.Contains(errOut, "cannot assign") {
		t.Fatalf("check failure: %d %q %q", code, out, errOut)
	}
}

func TestCheckedModuleRootAndExplicitGenericProject(t *testing.T) {
	dir := t.TempDir()
	putModule(t, dir, "lib.mk", `print("init"); enum Choice<T>{Empty,Value(T)}; fn id<T>(x:T){x}; {"Choice":Choice,"id":id}`)
	main := putModule(t, dir, "app/main.mk", `import "../lib.mk" as lib; let v=lib.id<lib.Choice<u8>>(lib.Choice<u8>.Value(42)); print(match v{lib.Choice<u8>.Empty=>0,lib.Choice<u8>.Value(x)=>i64(x)})`)
	code, out, errOut := invoke([]string{"check", "--types", "--module-root", dir, main}, "")
	if code != ExitOK || out != "" || errOut != "" {
		t.Fatalf("check: %d %q %q", code, out, errOut)
	}
	checkFileCommand(t, []string{"run", "--types", "--module-root", dir, main}, "init\n42\n")
}

func TestTypedModuleRootRejectsOutsideSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := putModule(t, t.TempDir(), "outside.mk", `print("secret"); {"value":42}`)
	if err := os.Symlink(outside, filepath.Join(dir, "escape.mk")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	main := putModule(t, dir, "main.mk", `print("entry"); import escape as escape;`)
	for _, command := range []string{"check", "run"} {
		code, out, errOut := invoke([]string{command, "--types", "--module-root", dir, main}, "")
		if code != ExitFailure || out != "" || !strings.Contains(errOut, "cannot import escape.mk:") {
			t.Fatalf("%s crossed module root: %d %q %q", command, code, out, errOut)
		}
	}
}
