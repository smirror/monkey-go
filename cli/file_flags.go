package cli

import (
	"flag"
	"io"
	"monkey-go/fileio"
	"os"
)

func runFile(args []string, streams Streams) int {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	rootPath := flags.String("fs-root", "", "grant read access within this directory")
	write := flags.Bool("fs-write", false, "add write access within the granted root")
	if err := flags.Parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	return runWithRoot(flags.Args(), streams, *rootPath, *write)
}

func runWithRoot(args []string, streams Streams, path string, write bool) int {
	if path == "" {
		if write {
			return usageError(streams.Err, "--fs-write requires --fs-root")
		}
		return executeFile(args, streams, fileExecution{})
	}
	return runGrantedFile(args, streams, path, write)
}

func runGrantedFile(args []string, streams Streams, path string, write bool) int {
	root, err := os.OpenRoot(path)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer func() { _ = root.Close() }()
	return executeFile(args, streams, fileExecution{files: fileio.Access{Root: root, Read: true, Write: write}})
}
