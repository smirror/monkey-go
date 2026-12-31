// Command monkey-codec generates a checked Monkey entry from schema.mk on stdin.
package main

import (
	"fmt"
	"io"
	"monkey-go/src/derive"
	"monkey-go/src/diagnostic"
	"monkey-go/src/fileio"
	"os"
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, in io.Reader, out, stderr io.Writer) int {
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, "usage: monkey-codec TYPE < schema.mk")
		return 2
	}
	input, err := io.ReadAll(io.LimitReader(in, fileio.MaxTextBytes+1))
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	source, reports := derive.Schema(input).Codec(args[0])
	if len(reports) != 0 {
		for _, d := range reports {
			_, _ = fmt.Fprint(stderr, diagnostic.Format(d))
		}
		return 1
	}
	if _, err := io.WriteString(out, source); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
