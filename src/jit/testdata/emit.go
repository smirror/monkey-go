// Emit LLVM IR for a single checked scalar program. See ../AOT.md.
package main

import (
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/jit"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: emit program.mk")
		os.Exit(2)
	}
	if err := emit(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func emit(path string) error {
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	checked := engine.AnalyzeTypes(path, string(source))
	if len(checked.Diagnostics) != 0 {
		return fmt.Errorf("%s", diagnostic.Format(checked.Diagnostics[0]))
	}
	ir, err := jit.Lower(checked)
	if err != nil {
		return err
	}
	_, err = fmt.Print(ir)
	return err
}
