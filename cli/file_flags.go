package cli

import (
	"flag"
	"io"
	"monkey-go/fileio"
	"os"
)

type runFlags struct {
	fileRoot   string
	moduleRoot string
	write      bool
	typed      bool
}

func runFile(args []string, streams Streams) int {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var grants runFlags
	flags.StringVar(&grants.fileRoot, "fs-root", "", "grant read access within this directory")
	flags.BoolVar(&grants.write, "fs-write", false, "add write access within the granted root")
	flags.StringVar(&grants.moduleRoot, "module-root", "", "grant module loading within this directory")
	flags.BoolVar(&grants.typed, "types", false, "check types before executing")
	if err := flags.Parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	return runWithRoots(flags.Args(), streams, grants)
}

func runWithRoots(args []string, streams Streams, grants runFlags) int {
	if len(args) == 0 {
		return usageError(streams.Err, "missing source file")
	}
	if grants.write && grants.fileRoot == "" {
		return usageError(streams.Err, "--fs-write requires --fs-root")
	}
	root, err := optionalRoot(grants.fileRoot)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer closeRoot(root)
	return runWithModules(args, streams, grants.moduleRoot, grants.typed, fileio.Access{
		Root: root, Read: root != nil, Write: grants.write,
	})
}

func runWithModules(args []string, streams Streams, moduleRoot string, typed bool, files fileio.Access) int {
	modules, root, err := moduleGrant(moduleRoot, args[0])
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer closeRoot(root)
	return executeFile(args, streams, fileExecution{files: files, modules: modules, typed: typed})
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
