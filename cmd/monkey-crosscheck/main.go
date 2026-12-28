// Command monkey-crosscheck solves and independently checks one bounded query.
package main

import (
	"context"
	"flag"
	"fmt"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/verify/crosscheck"
	"os"
	"time"
)

func main() {
	var opts verify.Options
	flag.StringVar(&opts.Function, "function", "", "function to verify")
	flag.BoolVar(&opts.Prove, "prove", false, "require a true Bool result")
	timeout := flag.Duration("timeout", 10*time.Second, "combined solver and cross-check timeout")
	flag.Parse()
	if flag.NArg() != 1 || opts.Function == "" || *timeout <= 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(flag.Arg(0), opts, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, "cross-check:", err)
		os.Exit(1)
	}
}

func run(path string, opts verify.Options, timeout time.Duration) error {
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
	count, err := crosscheck.Check(ctx, checked, opts, q, result)
	if err != nil {
		return err
	}
	if result.Status != verify.Verified {
		return fmt.Errorf("%s: failed (cross-checked %d assignments) %s", opts.Function, count, result.Counterexample)
	}
	fmt.Printf("%s: verified (cross-checked %d assignments)\n", opts.Function, count)
	return nil
}
