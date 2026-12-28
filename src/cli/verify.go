package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"time"
)

func runVerify(args []string, streams Streams) int {
	var options verify.Options
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&options.Function, "function", "", "function to verify")
	total := flags.Bool("total", false, "check structural termination and match coverage without SMT")
	flags.StringVar(&options.Requires, "requires", "", "precondition predicate")
	flags.StringVar(&options.Ensures, "ensures", "", "postcondition predicate")
	flags.BoolVar(&options.Prove, "prove", false, "prove that the Bool result is true")
	flags.IntVar(&options.MaxRecursionDepth, "max-recursion-depth", 0, "maximum active frames per function (0 rejects recursion; max 32)")
	flags.IntVar(&options.MaxLoopIterations, "max-loop-iterations", 0, "maximum iterations per loop invocation (0 rejects loops; max 32)")
	timeout := flags.Duration("timeout", 10*time.Second, "solver timeout")
	backend := flags.String("backend", "smt", "verification backend")
	emit := flags.Bool("emit-smt", false, "write SMT-LIB without solving")
	moduleRoot:=flags.String("module-root","","grant module source reads within this directory")
	if err := flags.Parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	if *total {
		var conflict string
		flags.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "total", "function", "module-root":
			default:
				conflict = f.Name
			}
		})
		if conflict != "" {
			return usageError(streams.Err, "--total cannot be combined with --"+conflict)
		}
	}
	if flags.NArg() != 1 || options.Function == "" {
		return usageError(streams.Err, "verify requires --function NAME and one source file")
	}
	if *timeout <= 0 || *backend != "smt" {
		return usageError(streams.Err, "use --backend smt and a positive --timeout")
	}
	filename := flags.Arg(0)
	source, err := os.ReadFile(filename)
	if err != nil { return ioFailure(streams.Err, err) }
	modules,root,err:=moduleGrant(*moduleRoot,filename)
	if err!=nil{return ioFailure(streams.Err,err)}
	defer closeRoot(root)
	session:=engine.NewTypeSessionWithModules(modules)
	checked := session.Analyze(filename, string(source))
	if len(checked.Diagnostics) != 0 { return reportDiagnostics(streams.Err, checked.Diagnostics) }
	if *total {
		if err := verify.CheckTotal(checked, options.Function); err != nil {
			return verificationError(streams.Err, err)
		}
		if _, err := fmt.Fprintf(streams.Out, "%s: structurally terminating; matches exhaustive; arithmetic safety not checked\n", options.Function); err != nil {
			return ioFailure(streams.Err, err)
		}
		return ExitOK
	}
	snapshots := session.CheckedModules()
	query, err := verify.BuildWithModules(checked, options, snapshots)
	if err != nil { return verificationError(streams.Err, err) }
	if *emit {
		if _, err := io.WriteString(streams.Out, query.Script()); err != nil { return ioFailure(streams.Err, err) }
		return ExitOK // export only, not a verification result
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	result, err := verify.Solve(ctx, query)
	if err != nil { return verificationError(streams.Err, err) }
	if _, err := fmt.Fprintf(streams.Out, "%s: %s\n", options.Function, result.Status); err != nil {
		return ioFailure(streams.Err, err)
	}
	if result.Status == verify.Verified {
		for _, note := range verify.ContractNotes(ctx, checked, options, snapshots) {
			if _, err := fmt.Fprintln(streams.Out, note); err != nil { return ioFailure(streams.Err, err) }
		}
		return ExitOK
	}
	if (options.MaxRecursionDepth > 0 || options.MaxLoopIterations > 0) && result.Status == verify.Failed {
		if _, err := fmt.Fprintln(streams.Out, "A counterexample may indicate a reachable recursion or loop cutoff rather than a runtime error."); err != nil { return ioFailure(streams.Err, err) }
	}
	if result.Counterexample != "" {
		for _, input := range query.Inputs {
			if _, err := fmt.Fprintf(streams.Out, "%s = %s\n", input.Symbol, input.Name); err != nil {
				return ioFailure(streams.Err, err)
			}
		}
		if _, err := fmt.Fprintln(streams.Out, result.Counterexample); err != nil { return ioFailure(streams.Err, err) }
	}
	return ExitFailure
}

func verificationError(out io.Writer, err error) int {
	_, _ = fmt.Fprintf(out, "verification error: %v\n", err)
	return ExitFailure
}
