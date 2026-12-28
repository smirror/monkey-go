package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"monkey-go/src/synthesis"
	"monkey-go/src/verify"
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

func TestSynthMissingSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.mk")
	out, reports := assertTypedCommand(t, []string{"synth", "--function", "f", path}, "", ExitFailure)
	if out != "" {
		t.Fatalf("unexpected stdout: %q", out)
	}
	if !strings.Contains(reports, "io error:") || !strings.Contains(reports, path) {
		t.Fatalf("stdout=%q stderr=%q", out, reports)
	}
}

func mixedTrials() []synthesis.Trial {
	return []synthesis.Trial{
		{Expression: "x", Assessment: verify.Assessment{Status: verify.Verified}},
		{Expression: "0", Assessment: verify.Assessment{
			Status:         verify.Failed,
			Inputs:         []verify.Input{{Symbol: "p0", Name: "x"}},
			Counterexample: "((p0 1))",
		}},
	}
}

func TestReportTrialsRequiresCompletedBatch(t *testing.T) {
	for _, tc := range []struct {
		err    error
		code   int
		report string
	}{
		{nil, ExitOK, ""},
		{context.DeadlineExceeded, ExitFailure, "verification error: context deadline exceeded\n"},
	} {
		var out, reports strings.Builder
		code := reportTrials(Streams{Out: &out, Err: &reports}, mixedTrials(), tc.err)
		if code != tc.code || reports.String() != tc.report {
			t.Errorf("batch error %v: exit=%d stderr=%q", tc.err, code, reports.String())
		}
		if want := "\"x\": verified \n\"0\": failed \np0 = x\n((p0 1))\n"; out.String() != want {
			t.Errorf("stdout=%q, want %q", out.String(), want)
		}
	}
}

func TestReportTrialsWriteFailures(t *testing.T) {
	for n := range 4 { // two statuses, input name, model
		var reports strings.Builder
		streams := Streams{Out: &failAfterWrites{remaining: n}, Err: &reports}
		code := reportTrials(streams, mixedTrials(), nil)
		if code != ExitFailure || !strings.Contains(reports.String(), "io error: write failed") {
			t.Errorf("write %d: exit=%d stderr=%q", n, code, reports.String())
		}
	}
}
