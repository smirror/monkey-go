// Command monkey-crosscheck solves and independently checks one bounded query.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/verify/crosscheck"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, diagnostics io.Writer) int {
	var opts verify.Options
	flags := flag.NewFlagSet("monkey-crosscheck", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	flags.StringVar(&opts.Function, "function", "", "function to verify")
	flags.BoolVar(&opts.Prove, "prove", false, "require a true Bool result")
	timeout := flags.Duration("timeout", 10*time.Second, "combined solver and cross-check timeout")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	missingTarget := flags.NArg() != 1 || opts.Function == ""
	if missingTarget || *timeout <= 0 {
		flags.Usage()
		return 2
	}
	if err := checkFile(flags.Arg(0), opts, *timeout, out); err != nil {
		_, _ = fmt.Fprintln(diagnostics, "cross-check:", err)
		return 1
	}
	return 0
}

func checkFile(path string, opts verify.Options, timeout time.Duration, out io.Writer) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	checked := engine.AnalyzeTypes(path, string(data))
	if len(checked.Diagnostics) != 0 {
		return fmt.Errorf("static analysis: %s", checked.Diagnostics[0].Message)
	}
	q, err := verify.Build(checked, opts)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	result, err := verify.Solve(ctx, q)
	if err != nil {
		return err
	}
	count, err := crosscheck.Check(ctx, checked, opts, crosscheck.Evidence{Query: q, Result: result})
	if err != nil {
		return err
	}
	return report(out, opts.Function, result, count)
}

func report(out io.Writer, name string, result verify.Result, count int) error {
	if result.Status != verify.Verified {
		return fmt.Errorf("%s: failed (cross-checked %d assignments) %s", name, count, result.Counterexample)
	}
	_, err := fmt.Fprintf(out, "%s: verified (cross-checked %d assignments)\n", name, count)
	return err
}
