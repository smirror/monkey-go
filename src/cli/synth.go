package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"monkey-go/src/synthesis"
	"monkey-go/src/verify"
)

func runSynth(args []string, streams Streams) int {
	var req synthesis.Request
	flags := flag.NewFlagSet("synth", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&req.Function, "function", "", "function containing one hole")
	timeout := flags.Duration("timeout", 10*time.Second, "overall budget")
	flags.DurationVar(&req.PerCandidate, "candidate-timeout", 2*time.Second, "per-expression budget")
	flags.Func("candidate", "external expression; repeat to compare", func(s string) error { req.Expressions = append(req.Expressions, s); return nil })
	if err := flags.Parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	if flags.NArg() != 1 || req.Function == "" {
		return usageError(streams.Err, "synth requires --function NAME and one file")
	}
	if *timeout <= 0 || req.PerCandidate <= 0 {
		return usageError(streams.Err, "positive timeouts required")
	}
	req.Filename = flags.Arg(0)
	source, err := os.ReadFile(req.Filename)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	req.Source = string(source)
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	results, err := synthesis.Prove(ctx, req)
	return reportTrials(streams, results, err)
}

func reportTrials(streams Streams, results []synthesis.Trial, err error) int {
	code := ExitFailure
	for _, r := range results {
		if e := writeTrial(streams.Out, r); e != nil {
			return ioFailure(streams.Err, e)
		}
		if r.Status == verify.Verified {
			code = ExitOK
		}
	}
	if err != nil {
		return verificationError(streams.Err, err)
	}
	if len(results) == 0 {
		return verificationError(streams.Err, fmt.Errorf("no candidates"))
	}
	return code
}

func writeTrial(out io.Writer, r synthesis.Trial) error {
	_, err := fmt.Fprintf(out, "%q: %s %s\n", r.Expression, r.Status, r.Detail)
	if err != nil || r.Counterexample == "" {
		return err
	}
	return showModel(out, r)
}

func showModel(out io.Writer, r synthesis.Trial) error {
	for _, input := range r.Inputs {
		if _, err := fmt.Fprintf(out, "%s = %s\n", input.Symbol, input.Name); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(out, r.Counterexample)
	return err
}
