package cli

import (
	"strings"
	"testing"
)

func TestMigrationModes(t *testing.T) {
	legacy := writeProgram(t, `print("start");let mut a=1; a="text";print(a)`)
	assertCheckResult(t, []string{"check", legacy}, ExitOK)
	checkFileCommand(t, []string{"run", legacy}, "start\ntext\n")
	checkFileCommand(t, []string{"run", "--engine=interp", "--types=false", legacy}, "start\ntext\n")
	assertCheckResult(t, []string{"check", "--types", legacy}, ExitFailure, "cannot assign String to i64")
	ported := writeProgram(t, `print("start");let mut a:i64|String=1; a="text";print(a)`)
	for _, flag := range []string{"--types", "--engine=vm"} {
		out, errOut := assertTypedCommand(t, []string{"run", flag, legacy}, "", ExitFailure)
		if out != "" || !strings.Contains(errOut, "cannot assign String to i64") {
			t.Fatal(out, errOut)
		}
		checkFileCommand(t, []string{"run", flag, ported}, "start\ntext\n")
	}
}

func TestCheckedREPLParity(t *testing.T) {
	const source = `fn size(xs){xs.len()};size([1])
size(["a","b"])
let mut n=1
n+=2; 1/0
n="wrong"
n
input("line> ")
日本
exit
`
	out, reports := assertTypedCommand(t, []string{"repl", "--types"}, source, ExitOK)
	got, errOut := assertTypedCommand(t, []string{"repl", "--engine=vm"}, source, ExitOK)
	if got != out || errOut != reports {
		t.Fatalf("interp %q %q\nvm %q %q", out, reports, got, errOut)
	}
	for _, want := range []string{">> 1\n", ">> 2\n", ">> 3\n", "line> Ok(Some(日本))"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	for _, want := range []string{"division by zero", "cannot assign String to i64"} {
		if !strings.Contains(reports, want) {
			t.Fatalf("missing %q in %q", want, reports)
		}
	}
}
func TestVMAlwaysChecks(t *testing.T) {
	path := writeProgram(t, `print("early");if 1{print(42)}`)
	out, errOut := assertTypedCommand(t, []string{"run", "--engine=vm", "--types=false", path}, "", ExitFailure)
	if out != "" || !strings.Contains(errOut, "cannot assign i64 to Bool") {
		t.Fatal(out, errOut)
	}
}
