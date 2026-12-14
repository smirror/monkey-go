package cli

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"monkey-go/src/programio"
)

// The VM always consumes a successful checked program. No interpreter
// fallback is allowed, and run never prints the final expression implicitly.
func executeVM(args []string, source string, streams Streams) int {
	checked := engine.AnalyzeTypes(args[0], source)
	if len(checked.Diagnostics) != 0 {
		return reportDiagnostics(streams.Err, checked.Diagnostics)
	}
	program, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		return reportDiagnostics(streams.Err, reports)
	}
	result := vm.RunWithOptions(program, vm.Options{Stdout: streams.Out, Args: args[1:],Stdin:programio.NewLines(streams.In)})
	return reportDiagnostics(streams.Err, result.Diagnostics)
}
