package cli

import (
	"monkey-go/src/verify"
	"strings"
	"testing"
)

// Exercise the reporting boundary independently of the optional Z3 executable.
func TestVerifyUnverifiedOutput(t *testing.T) {
	inputs := []verify.Input{{Name: "n", Symbol: "p0"}, {Name: "limit", Symbol: "p1"}}
	const model = "((p0 3) (p1 2))"
	const example = "p0 = n\np1 = limit\n" + model + "\n"
	const cutoff = "A counterexample may indicate a reachable recursion or loop cutoff rather than a runtime error.\n"
	for _, tc := range []struct {
		name   string
		depth  int
		result verify.Result
		want   string
	}{
		{"unbounded", 0, verify.Result{Status: verify.Failed, Counterexample: model}, example},
		{"bounded", 2, verify.Result{Status: verify.Failed, Counterexample: model}, cutoff + example},
		{"no model", 2, verify.Result{Status: verify.Failed}, cutoff},
		{"inconclusive", 2, verify.Result{Status: verify.Unknown}, ""},
	} {
		cmd := verifyCommand{options: verify.Options{MaxRecursionDepth: tc.depth}}
		var out, errOut strings.Builder
		code := cmd.reportUnverified(tc.result, inputs, Streams{Out: &out, Err: &errOut})
		if code != ExitFailure || errOut.Len() != 0 {
			t.Fatal(tc.name, code, errOut.String())
		}
		if out.String() != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.name, out.String(), tc.want)
		}
	}
}

func expectVerifyWriteFailure(t *testing.T, code int, errOut string) {
	t.Helper()
	if code != ExitFailure || !strings.Contains(errOut, "io error: write failed") {
		t.Fatalf("expected output failure, got exit %d and stderr %q", code, errOut)
	}
}

func TestVerifyCounterexampleWriteFailures(t *testing.T) {
	cmd := verifyCommand{options: verify.Options{MaxLoopIterations: 1}}
	result := verify.Result{Status: verify.Failed, Counterexample: "((p0 2))"}
	inputs := []verify.Input{{Name: "count", Symbol: "p0"}}
	for i, stage := range []string{"cutoff warning", "input mapping", "model"} {
		t.Run(stage, func(t *testing.T) {
			var errOut strings.Builder
			streams := Streams{Out: &failAfterWrites{remaining: i}, Err: &errOut}
			code := cmd.reportUnverified(result, inputs, streams)
			expectVerifyWriteFailure(t, code, errOut.String())
		})
	}
}

func TestVerifyContractNotesOutput(t *testing.T) {
	notes := []string{"requires: satisfiable", "ensures: checked"}
	var out, errOut strings.Builder
	streams := Streams{Out: &out, Err: &errOut}
	if code := reportContractNotes(notes, streams); code != ExitOK || errOut.Len() != 0 {
		t.Fatal(code, errOut.String())
	}
	if out.String() != "requires: satisfiable\nensures: checked\n" {
		t.Fatalf("unexpected contract notes: %q", out.String())
	}
	streams.Out = &failAfterWrites{remaining: 1}
	code := reportContractNotes(notes, streams)
	expectVerifyWriteFailure(t, code, errOut.String())
}
