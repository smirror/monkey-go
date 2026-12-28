package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"monkey-go/src/verify"
	"os"
	"time"
)

type verifyCommand struct {
	options              verify.Options
	filename, moduleRoot string
	total, emit          bool
	timeout              time.Duration
}

func (cmd *verifyCommand) parse(args []string) error {
	options := &cmd.options
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&options.Function, "function", "", "function to verify")
	flags.BoolVar(&cmd.total, "total", false, "check structural termination and match coverage without SMT")
	flags.StringVar(&options.Requires, "requires", "", "precondition predicate")
	flags.StringVar(&options.Ensures, "ensures", "", "postcondition predicate")
	flags.BoolVar(&options.Prove, "prove", false, "prove that the Bool result is true")
	flags.IntVar(&options.MaxRecursionDepth, "max-recursion-depth", 0, "maximum active frames per function (0 rejects recursion; max 32)")
	flags.IntVar(&options.MaxLoopIterations, "max-loop-iterations", 0, "maximum iterations per loop invocation (0 rejects loops; max 32)")
	flags.DurationVar(&cmd.timeout, "timeout", 10*time.Second, "solver timeout")
	backend := flags.String("backend", "smt", "verification backend")
	flags.BoolVar(&cmd.emit, "emit-smt", false, "write SMT-LIB without solving")
	flags.StringVar(&cmd.moduleRoot, "module-root", "", "grant module source reads within this directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if cmd.total {
		if err := checkTotalFlags(flags); err != nil {
			return err
		}
	}
	if flags.NArg() != 1 || options.Function == "" {
		return fmt.Errorf("verify requires --function NAME and one source file")
	}
	if cmd.timeout <= 0 || *backend != "smt" {
		return fmt.Errorf("use --backend smt and a positive --timeout")
	}
	cmd.filename = flags.Arg(0)
	return nil
}

func checkTotalFlags(flags *flag.FlagSet) error {
	var conflict error
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "total", "function", "module-root":
		default:
			conflict = fmt.Errorf("--total cannot be combined with --%s", f.Name)
		}
	})
	return conflict
}

func runVerify(args []string, streams Streams) int {
	var cmd verifyCommand
	if err := cmd.parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	source, err := os.ReadFile(cmd.filename)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	modules, root, err := moduleGrant(cmd.moduleRoot, cmd.filename)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer closeRoot(root)
	session := engine.NewTypeSessionWithModules(modules)
	checked := session.Analyze(cmd.filename, string(source))
	if len(checked.Diagnostics) != 0 {
		return reportDiagnostics(streams.Err, checked.Diagnostics)
	}
	if cmd.total {
		return verifyTotal(checked, cmd.options.Function, streams)
	}
	return cmd.verifySMT(checked, session.CheckedModules(), streams)
}

func verifyTotal(checked *typecheck.Result, name string, streams Streams) int {
	if err := verify.CheckTotal(checked, name); err != nil {
		return verificationError(streams.Err, err)
	}
	if _, err := fmt.Fprintf(streams.Out, "%s: structurally terminating; matches exhaustive; arithmetic safety not checked\n", name); err != nil {
		return ioFailure(streams.Err, err)
	}
	return ExitOK
}

func (cmd verifyCommand) verifySMT(checked *typecheck.Result, snapshots []typecheck.ModuleSnapshot, streams Streams) int {
	query, err := verify.BuildWithModules(checked, cmd.options, snapshots)
	if err != nil {
		return verificationError(streams.Err, err)
	}
	if cmd.emit {
		if _, err := io.WriteString(streams.Out, query.Script()); err != nil {
			return ioFailure(streams.Err, err)
		}
		return ExitOK // export only, not a verification result
	}
	ctx, cancel := context.WithTimeout(context.Background(), cmd.timeout)
	defer cancel()
	result, err := verify.Solve(ctx, query)
	if err != nil {
		return verificationError(streams.Err, err)
	}
	if _, err := fmt.Fprintf(streams.Out, "%s: %s\n", cmd.options.Function, result.Status); err != nil {
		return ioFailure(streams.Err, err)
	}
	if result.Status != verify.Verified {
		return cmd.reportUnverified(result, query.Inputs, streams)
	}
	return reportContractNotes(verify.ContractNotes(ctx, checked, cmd.options, snapshots), streams)
}

func reportContractNotes(notes []string, streams Streams) int {
	for _, note := range notes {
		if _, err := fmt.Fprintln(streams.Out, note); err != nil {
			return ioFailure(streams.Err, err)
		}
	}
	return ExitOK
}

func (cmd verifyCommand) reportUnverified(result verify.Result, inputs []verify.Input, streams Streams) int {
	bounded := cmd.options.MaxRecursionDepth > 0 || cmd.options.MaxLoopIterations > 0
	if bounded && result.Status == verify.Failed {
		if _, err := fmt.Fprintln(streams.Out, "A counterexample may indicate a reachable recursion or loop cutoff rather than a runtime error."); err != nil {
			return ioFailure(streams.Err, err)
		}
	}
	if err := writeCounterexample(streams.Out, inputs, result.Counterexample); err != nil {
		return ioFailure(streams.Err, err)
	}
	return ExitFailure
}

func writeCounterexample(out io.Writer, inputs []verify.Input, model string) error {
	if model == "" {
		return nil
	}
	for _, input := range inputs {
		if _, err := fmt.Fprintf(out, "%s = %s\n", input.Symbol, input.Name); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(out, model)
	return err
}

func verificationError(out io.Writer, err error) int {
	_, _ = fmt.Fprintf(out, "verification error: %v\n", err)
	return ExitFailure
}
