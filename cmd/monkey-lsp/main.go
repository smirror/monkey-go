// Command monkey-lsp serves a single editor over stdin and stdout.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"monkey-go/src/lsp"
	"os"
	"path/filepath"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, stderr io.Writer) int {
	flags := flag.NewFlagSet("monkey-lsp", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("module-root", "", "grant source reads in this directory")
	if err := flags.Parse(args); err == flag.ErrHelp {
		return 0
	} else if err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		flags.Usage()
		return 2
	}
	if err := serve(*path, in, out); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func serve(path string, in io.Reader, out io.Writer) error {
	if path == "" {
		return lsp.Serve(in, out, nil)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return err
	}
	return errors.Join(lsp.Serve(in, out, root), root.Close())
}
