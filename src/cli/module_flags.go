package cli

import (
	"errors"
	"flag"
	"io"
	"io/fs"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"os"
	"path/filepath"
)

func runREPL(args []string, streams Streams) int {
	flags := flag.NewFlagSet("repl", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	path := flags.String("module-root", "", "grant module loading within this directory")
	typed := flags.Bool("types", false, "check types before each submission")
	backend:=flags.String("engine","interp","execution backend (interp or vm)")
	if err := flags.Parse(args); err != nil {
		return usageError(streams.Err, err.Error())
	}
	if flags.NArg() != 0 {
		return usageError(streams.Err, "repl takes no positional arguments")
	}
	switch *backend{
	case "vm":
		if *path!=""{return usageError(streams.Err,"VM module grants are not supported")}
		return startREPL(streams,replExecution{typed:true,vm:true})
	case "interp":
	default:
		return usageError(streams.Err,"unknown execution engine: "+*backend)
	}
	modules, root, err := moduleGrant(*path, "")
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	defer closeRoot(root)
	return startREPL(streams,replExecution{modules:modules,typed:*typed})
}

// moduleGrant does not grant read_file/write_file access. The root is
// borrowed by the session and closed by its CLI owner.
func moduleGrant(path, filename string) (engine.ModuleOptions, *os.Root, error) {
	if path == "" {
		return engine.ModuleOptions{}, nil, nil
	}
	entry, err := moduleEntry(path, filename)
	if err != nil {
		return engine.ModuleOptions{}, nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return engine.ModuleOptions{}, nil, err
	}
	return engine.ModuleOptions{
		Source: fileio.Access{Root: root, Read: true}, Entry: entry,
	}, root, nil
}

func moduleEntry(root, filename string) (string, error) {
	if filename == "" {
		return "", nil // REPL resolves from the granted root.
	}
	rootPath, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	filePath, err := filepath.Abs(filename)
	if err != nil {
		return "", err
	}
	return relativeEntry(rootPath, filePath)
}

func relativeEntry(root, filename string) (string, error) {
	name, err := filepath.Rel(root, filename)
	if err != nil {
		return "", err
	}
	name = filepath.ToSlash(name)
	if name == "." || !fs.ValidPath(name) {
		return "", errors.New("source file must be inside the module root")
	}
	return name, nil
}
