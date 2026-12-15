package cli

import (
	"monkey-go/src/engine"
	"monkey-go/src/programio"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
)

// File execution and the REPL share the checked module and VM boundary.
// No interpreter fallback or implicit printing of the final value occurs.
func (mode fileExecution) executor(args []string, streams Streams) func(string, string) engine.Result {
	input := programio.NewLines(streams.In)
	if mode.vm {
		options := vm.Options{Files: mode.files, Stdout: streams.Out, Args: args, Stdin: input}
		return vmrepl.NewSessionWithModules(options, mode.modules).Execute
	}
	return engine.NewSession(engine.Options{
		Stdout: streams.Out, Args: args, Files: mode.files, Stdin: input,
		Modules: mode.modules, Typed: mode.typed,
	}).Execute
}
