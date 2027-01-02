package conformance

import (
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
)

func checkedInterpreter(options engine.Options) Session {
	options.Typed = true
	return engine.NewSession(options)
}

func checkedVM(o engine.Options) Session {
	return vmrepl.NewSessionWithModules(vm.Options{
		Trace: o.Trace, Stdout: o.Stdout, Stdin: o.Stdin,
		Args: o.Args, Files: o.Files, CallI64: o.CallI64,
	}, o.Modules)
}
