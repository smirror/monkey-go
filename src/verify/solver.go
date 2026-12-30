package verify

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type Status string

const (
	Verified Status = "verified"
	Failed   Status = "failed"
	Unknown  Status = "unknown"
)

type Result struct {
	Status Status
	// Counterexample is the solver's SMT-LIB get-value output, when available.
	Counterexample string
}

func parseStatus(output string) (Status, error) {
	switch strings.TrimSpace(output) {
	case "unsat":
		return Verified, nil
	case "sat":
		return Failed, nil
	case "unknown":
		return Unknown, nil
	default:
		return Unknown, fmt.Errorf("unexpected SMT solver response: %q", output)
	}
}

// Solve invokes an optional, host-installed Z3 binary. Cancellation applies
// to both queries. No solver failure, timeout, or unknown is a proof.
func Solve(ctx context.Context, q Query) (Result, error) {
	output, err := z3(ctx, q.Script())
	if err != nil {
		return Result{Status: Unknown}, err
	}
	status, err := parseStatus(output)
	if err != nil {
		return Result{Status: Unknown}, err
	}
	result := Result{Status: status}
	if status == Failed && len(q.Inputs) != 0 {
		var names []string
		for _, input := range q.Inputs {
			names = append(names, input.Symbol)
		}
		// Ask for a model only after SAT. Failure to retrieve a model does
		// not turn the already discovered counterexample into a proof.
		model, err := z3(ctx, q.Script()+"(get-value ("+strings.Join(names, " ")+"))\n")
		first, rest, found := strings.Cut(strings.TrimSpace(model), "\n")
		if err == nil && found && strings.TrimSpace(first) == "sat" {
			result.Counterexample = strings.TrimSpace(rest)
		}
	}
	return result, nil
}

func z3(ctx context.Context, script string) (string, error) {
	cmd := exec.CommandContext(ctx, "z3", "-in", "-smt2")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("SMT verification interrupted: %w", ctx.Err())
	}
	if err != nil {
		return "", fmt.Errorf("Z3 failed (install z3 and make it available on PATH): %w", err)
	}
	return string(out), nil
}
