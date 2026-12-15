package cli

import (
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"monkey-go/src/programio"
)

// File execution and the REPL share the checked module and VM boundary.
// No interpreter fallback or implicit printing of the final value occurs.
func executeVM(args []string,source string,streams Streams,mode fileExecution)int{
	options:=vm.Options{Files:mode.files,Stdout:streams.Out,Args:args[1:],Stdin:programio.NewLines(streams.In)}
	session:=vmrepl.NewSessionWithModules(options,mode.modules)
	result:=session.Execute(args[0],source)
	return reportDiagnostics(streams.Err,result.Diagnostics)
}
