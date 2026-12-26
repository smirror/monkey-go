package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func contractProgram(t *testing.T) string {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
	return writeProgram(t, "fn f(x:i64)->i64\n requires {1/0 == x}\n ensures(v){v/0==x}\n {x+1}\n print(f(41))")
}

func TestContractExecution(t *testing.T) {
	path := contractProgram(t)
	for _, args := range [][]string{{"run", "--types"}, {"run", "--engine=vm"}} {
		code, out, errOut := invoke(append(args, path), "")
		if code != ExitOK || errOut != "" {
			t.Fatal(args, code, errOut)
		}
		if out != "42\n" {
			t.Fatalf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	code, _, msg := invoke([]string{"run", path}, "")
	if code != ExitFailure || !strings.Contains(msg, "type annotations require static checking") {
		t.Fatal(code, msg)
	}
}

func TestContractExport(t *testing.T) {
	path := contractProgram(t)
	args := []string{"verify", "--function", "f", "--emit-smt"}
	code, out, errOut := invoke(append(args, path), "")
	if code != ExitOK || errOut != "" {
		t.Fatal(code, errOut)
	}
	if !strings.HasSuffix(out, "(check-sat)\n") || strings.Contains(out, "verified") {
		t.Fatal(code, out, errOut)
	}
	code, _, errOut = invoke(append(args, "--requires", "p", path), "")
	if code != ExitFailure {
		t.Fatal(code, errOut)
	}
	if !strings.Contains(errOut, path+":2:") || !strings.Contains(errOut, "duplicate --requires") {
		t.Fatal(code, errOut)
	}
}

func TestVerifyContractNotes(t *testing.T) {
	requireZ3(t)
	for _, tc := range []struct{ source, flags, want string }{
		{"fn f(x:i64)->i64 requires{x<3} ensures(r){r>x}{x+1}", "", "requires: satisfiable\nensures: checked"},
		{"fn f(x:i64)->i64 requires{false} ensures(r){false}{x+1}", "", "requires: empty domain (vacuous verification)"},
		{"fn f(x:i64)->i64 ensures(r){true}{x}", "", "ensures: unconstrained"},
		{"fn f(x:i64)->i64 {x+1};fn p(x:i64|Bool)->Bool{x==true}", "--requires p", "requires: empty domain"},
		{"fn f(x:i64)->i64 {x};fn p(x:i64,r:i64|Bool)->Bool{r!=true}", "--ensures p", "ensures: unconstrained"},
	} {
		args := append([]string{"verify", "--function", "f"}, strings.Fields(tc.flags)...)
		code, out, errOut := invoke(append(args, writeProgram(t, tc.source)), "")
		if code != ExitOK || errOut != "" {
			t.Fatal(tc.source, code, errOut)
		}
		if !strings.Contains(out, "f: verified\n"+tc.want) {
			t.Errorf("%s: %d %q %q", tc.source, code, out, errOut)
		}
		if strings.Contains(tc.want, "empty domain") && strings.Contains(out, "ensures: checked") {
			t.Fatal(out)
		}
	}
}

func TestVerifyImportedContractIsNotAssumed(t *testing.T) {
	requireZ3(t)
	path := writeProgram(t, `let lib=import("lib.mk");fn f(x:i64){lib.inc(x)}`)
	dir := filepath.Dir(path)
	source := `print("side effect");fn inc(x:i64)->i64 requires{false}{x+1};{"inc":inc}`
	if err := os.WriteFile(filepath.Join(dir, "lib.mk"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := invoke([]string{"verify", "--function", "f", "--module-root", dir, path}, "")
	if code != ExitFailure || errOut != "" {
		t.Fatal(code, errOut)
	}
	if strings.Contains(out, "side effect") || !strings.Contains(out, "((p0 9223372036854775807))") {
		t.Fatal(code, out, errOut)
	}
}
