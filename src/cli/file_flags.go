package cli

import (
	"flag"
	"io"
	"monkey-go/src/fileio"
	"os"
)

type runFlags struct {
	backend    string
	fileRoot   string
	moduleRoot string
	write      bool
	typed      bool
	testing    bool
	shadowOptions
	audit *shadowRun
}

func runFile(command string, args []string, streams Streams) int {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	grants := runFlags{testing: command == "test"}
	flags.StringVar(&grants.backend, "engine", "interp", "execution backend (interp or vm)")
	flags.StringVar(&grants.fileRoot, "fs-root", "", "grant read access within this directory")
	flags.BoolVar(&grants.write, "fs-write", false, "add write access within the granted root")
	flags.StringVar(&grants.moduleRoot, "module-root", "", "grant module loading within this directory")
	if grants.testing {
		grants.typed = true
		flags.StringVar(&grants.dir, "shadow", "", "audit test selection in a private directory")
		flags.StringVar(&grants.inputs, "fixed-input-digest", "", "digest of all fixed file inputs")
		flags.BoolVar(&grants.force, "force-all", false, "select every test")
	} else {
		flags.BoolVar(&grants.typed, "types", false, "check types before executing")
	}
	if err := flags.Parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	return runWithRoots(flags.Args(), streams, grants)
}

func runWithRoots(args []string, streams Streams, grants runFlags) int {
	if len(args) == 0 {
		return usageError(streams.Err, "missing source file")
	}
	switch grants.backend {
	case "vm", "", "interp":
	default:
		return usageError(streams.Err, "unknown execution engine: "+grants.backend)
	}
	if grants.write && grants.fileRoot == "" {
		return usageError(streams.Err, "--fs-write requires --fs-root")
	}
	root, err := optionalRoot(grants.fileRoot)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer closeRoot(root)
	files := fileio.Access{Root: root, Read: root != nil, Write: grants.write}
	if grants.testing {
		return runTests(args, streams, grants, files)
	}
	return runWithModules(args, streams, grants, files)
}

func runWithModules(args []string, streams Streams, grants runFlags, files fileio.Access) int {
	modules, root, err := moduleGrant(grants.moduleRoot, args[0])
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer closeRoot(root)
	mode := fileExecution{files: files, modules: modules, typed: grants.typed || grants.backend == "vm", vm: grants.backend == "vm"}
	if grants.testing {
		return testFile(args[0], mode, streams, grants.audit)
	}
	return executeFile(args, streams, mode)
}

func optionalRoot(path string) (*os.Root, error) {
	if path == "" {
		return nil, nil
	}
	return os.OpenRoot(path)
}

func closeRoot(root *os.Root) {
	if root != nil {
		_ = root.Close()
	}
}
