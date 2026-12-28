package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const withdrawHole = `fn withdraw(balance:u64, amount:u64)->u64
requires { amount <= balance }
ensures(result) { result + amount == balance }
{ ?body }`

func TestSynthWithdraw(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		t.Skip("requires z3")
	}
	path := writeProgram(t, withdrawHole)
	args := []string{"synth", "--function", "withdraw", path}
	out, reports := assertTypedCommand(t, args, "", ExitOK)
	for _, part := range []string{`"balance - amount": verified`, `"amount - balance": failed`, " = balance", " = amount", "(("} {
		if !strings.Contains(out, part) {
			t.Errorf("missing %q in %s %s", part, out, reports)
		}
	}
	same, err := os.ReadFile(path)
	if err != nil || string(same) != withdrawHole {
		t.Fatal("source changed", err)
	}
	out, _ = assertTypedCommand(t, []string{"synth", "--function", "withdraw", "--candidate", "amount - balance", path}, "", ExitFailure)
	if !strings.Contains(out, "failed") || !strings.Contains(out, "((") {
		t.Fatal(out)
	}
}

func TestAdoptedWithdrawal(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		t.Skip("requires z3")
	}
	path := writeProgram(t, strings.Replace(withdrawHole, "?body", "(balance - amount)", 1)+`;print(withdraw(75,33))`)
	out, _ := assertTypedCommand(t, []string{"verify", "--function", "withdraw", path}, "", ExitOK)
	if !strings.Contains(out, "withdraw: verified") {
		t.Fatal(out)
	}
	for _, mode := range []string{"--types", "--engine=vm"} {
		out, _ = assertTypedCommand(t, []string{"run", mode, path}, "", ExitOK)
		if out != "42\n" {
			t.Fatal(mode, out)
		}
	}
}

func TestSynthNoSolver(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	path := writeProgram(t, withdrawHole)
	out, _ := assertTypedCommand(t, []string{"synth", "--function", "withdraw", "--candidate", "balance - amount", path}, "", ExitFailure)
	if !strings.Contains(out, "solver-unavailable") {
		t.Fatal(out)
	}
}

func TestSynthUsage(t *testing.T) {
	for _, args := range [][]string{{"synth"}, {"synth", "--unknown"}, {"synth", "--function", "f", "--timeout", "0", "x"}} {
		assertTypedCommand(t, args, "", ExitUsage)
	}
	path := writeProgram(t, `fn f()->Bool{?body}`)
	_, notes := assertTypedCommand(t, []string{"synth", "--function", "f", path}, "", ExitFailure)
	if !strings.Contains(notes, "no candidates") {
		t.Fatal(notes)
	}
}
