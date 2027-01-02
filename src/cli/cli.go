// Package cli translates command-line requests into engine and REPL operations.
package cli

import (
	"flag"
	"fmt"
	"io"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/repl"
	"os"
	"os/user"
)

const (
	ExitOK      = 0
	ExitFailure = 1
	ExitUsage   = 2
)

const usage = "Usage: monkey [repl [--engine=interp|vm] [--types] [--module-root DIR] | run [--engine=interp|vm] [--types] [--module-root DIR] [--fs-root DIR] [--fs-write] <file> [args...] | check [--types] [--modules] [--module-root DIR] <file> | verify --function NAME [options] <file> | synth --function NAME [options] <file> | fmt [--check|--diff|--write] <file>... | test [--engine=interp|vm] [--module-root DIR] [--fs-root DIR] [--fs-write] [--shadow DIR] [--fixed-input-digest DIGEST] [--force-all] <file|dir>... | help]\n"

// Streams separates the process boundary from the command implementation.
// Callers supply non-nil readers and writers.
type Streams struct {
	In       io.Reader
	Out, Err io.Writer
}

// Run is a testable command entry point. Only main calls os.Exit.
func Run(args []string, streams Streams) int {
	if len(args) == 0 {
		return runREPL(nil, streams)
	}
	switch args[0] {
	case "repl":
		return runREPL(args[1:], streams)
	case "run", "test":
		return runFile(args[0], args[1:], streams)
	case "help", "-h", "--help":
		return showHelp(args[1:], streams)
	default:
		return runStaticCommand(args[0], args[1:], streams)
	}
}

func runStaticCommand(command string, args []string, streams Streams) int {
	switch command {
	case "check":
		return runCheck(args, streams)
	case "fmt":
		return runFormat(args, streams)
	case "verify":
		return runVerify(args, streams)
	case "synth":
		return runSynth(args, streams)
	default:
		return usageError(streams.Err, "unknown command: "+command)
	}
}

func showHelp(args []string, streams Streams) int {
	if len(args) != 0 {
		return usageError(streams.Err, "help takes no arguments")
	}
	if _, err := io.WriteString(streams.Out, usage); err != nil {
		return ioFailure(streams.Err, err)
	}
	return ExitOK
}

type replExecution struct {
	modules engine.ModuleOptions
	typed   bool
	vm      bool
}

func startREPL(streams Streams, mode replExecution) int {
	current, _ := user.Current()
	name := username(current)
	if _, err := fmt.Fprintf(streams.Out, "Hello %s! This is the Monkey programming language!\nFeel free to type in commands\nType 'exit' or press Ctrl+D (EOF) to quit.\n", name); err != nil {
		return ioFailure(streams.Err, err)
	}
	return finishREPL(streams, name, mode)
}

func username(current *user.User) string {
	if current == nil {
		return "user"
	}
	return current.Username
}

func finishREPL(streams Streams, name string, mode replExecution) int {
	if !runREPLBackend(streams, mode) {
		return ExitFailure
	}
	if _, err := fmt.Fprintf(streams.Out, "Goodbye %s!\nSee you again!\n", name); err != nil {
		return ioFailure(streams.Err, err)
	}
	return ExitOK
}

type fileExecution struct {
	vm         bool
	checkOnly  bool
	checkTypes bool
	inspect    bool
	typed      bool
	files      fileio.Access
	modules    engine.ModuleOptions
}

func runCheck(args []string, streams Streams) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	typed := flags.Bool("types", false, "check types")
	inspect := flags.Bool("modules", false, "report checked imports and public signatures")
	path := flags.String("module-root", "", "grant module source loading")
	if err := flags.Parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	if flags.NArg() != 1 {
		if flags.NArg() == 0 {
			return usageError(streams.Err, "missing source file")
		}
		return usageError(streams.Err, "check takes exactly one source file")
	}
	checkTypes := *typed || *inspect
	if *path != "" && !checkTypes {
		return usageError(streams.Err, "check --module-root requires --types or --modules")
	}
	modules, root, err := moduleGrant(*path, flags.Arg(0))
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer closeRoot(root)
	return executeFile(flags.Args(), streams, fileExecution{checkOnly: true, checkTypes: checkTypes, inspect: *inspect, modules: modules})
}

func executeFile(args []string, streams Streams, mode fileExecution) int {
	if len(args) == 0 {
		return usageError(streams.Err, "missing source file")
	}
	if mode.checkOnly && len(args) != 1 {
		return usageError(streams.Err, "check takes exactly one source file")
	}
	source, err := os.ReadFile(args[0])
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	return processSource(args, string(source), streams, mode)
}

func processSource(args []string, source string, streams Streams, mode fileExecution) int {
	if mode.checkOnly {
		if mode.checkTypes {
			return mode.checkSource(args[0], source, streams)
		}
		return reportDiagnostics(streams.Err, engine.Check(args[0], source))
	}
	execute := mode.executor(args[1:], streams)
	result := execute(args[0], source)
	return reportDiagnostics(streams.Err, result.Diagnostics)
}

func reportDiagnostics(out io.Writer, reports []diagnostic.Diagnostic) int {
	for _, report := range reports {
		if err := diagnostic.Write(out, report); err != nil {
			return ExitFailure
		}
	}
	if len(reports) == 0 {
		return ExitOK
	}
	switch reports[0].Kind {
	case diagnostic.Syntax, diagnostic.Macro:
		return ExitUsage
	default:
		return ExitFailure
	}
}

func usageError(out io.Writer, message string) int {
	_, _ = io.WriteString(out, message+"\n"+usage)
	return ExitUsage
}

func ioFailure(out io.Writer, err error) int {
	_ = diagnostic.Write(out, diagnostic.Diagnostic{Kind: diagnostic.IO, Message: err.Error()})
	return ExitFailure
}

func runREPLBackend(streams Streams, mode replExecution) bool {
	if mode.vm {
		return repl.RunWithVMModules(streams.In, streams.Out, streams.Err, mode.modules)
	}
	return repl.RunWithOptions(streams.In, streams.Out, streams.Err, engine.Options{Modules: mode.modules, Typed: mode.typed})
}
