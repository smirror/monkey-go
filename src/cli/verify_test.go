package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyExportDoesNotExecute(t *testing.T) {
	path := writeProgram(t, "fn f(x:u64){x-x}; print(42)")
	code, out, errOut := invoke([]string{"verify", "--function", "f", "--emit-smt", path}, "")
	if code != ExitOK || errOut != "" || !strings.Contains(out, "(check-sat)") ||
		strings.Contains(out, "\n42\n") || strings.Contains(out, "verified") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestVerifyRejectsInvalidOrUnsupportedSource(t *testing.T) {
	for _, source := range []string{"let = 1", "fn f(x:i64){print(x);x}"} {
		code, _, _ := invoke([]string{"verify", "--function", "f", "--emit-smt", writeProgram(t, source)}, "")
		if code == ExitOK {
			t.Fatalf("accepted %q", source)
		}
	}
	code, _, _ := invoke([]string{"verify"}, "")
	if code != ExitUsage {
		t.Fatal(code)
	}
}

func requireZ3(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
}

func TestVerifyExitStatusWithZ3(t *testing.T) {
	requireZ3(t)
	for _, tc := range []struct {
		source, want string
		code         int
	}{
		{"fn f(x:u8){x-x}", "f: verified", ExitOK},
		{"fn f(x:u8){x+1}", "f: failed", ExitFailure},
	} {
		code, out, errOut := invoke([]string{"verify", "--function", "f", writeProgram(t, tc.source)}, "")
		if code != tc.code || errOut != "" || !strings.Contains(out, tc.want) {
			t.Fatalf("%d %q %q", code, out, errOut)
		}
	}
}
func TestVerifySourceOnlyModuleGrant(t *testing.T) {
	path := writeProgram(t, `import lib as lib;fn f(x:i64){lib.id(x)==x}`)
	dir := filepath.Dir(path)
	source := `print("side effect");fn id<T>(x:T)->T{x};{"id":id}`
	if err := os.WriteFile(filepath.Join(dir, "lib.mk"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"verify", "--function", "f", "--emit-smt", "--prove"}
	if code, _, _ := invoke(append(args, path), ""); code == ExitOK {
		t.Fatal("ungranted source loaded")
	}
	if code, _, _ := invoke(append(args, "--module-root", t.TempDir(), path), ""); code == ExitOK {
		t.Fatal("accepted entry outside grant")
	}
	code, out, errOut := invoke(append(args, "--module-root", dir, path), "")
	if code != ExitOK || errOut != "" {
		t.Fatal(code, errOut)
	}
	if strings.Contains(out, "side effect") || !strings.Contains(out, "(check-sat)") {
		t.Fatal(out)
	}
}
