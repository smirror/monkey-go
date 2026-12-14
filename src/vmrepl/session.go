// Package vmrepl coordinates the shared checked frontend with persistent
// compilation and VM execution. It never replays previous source.
package vmrepl

import(
	"monkey-go/src/compiler"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
)

type Session struct{
	types *engine.TypeSession
	compiler compiler.Session
	runtime *vm.Session
	failure []diagnostic.Diagnostic
}

func NewSession(options vm.Options)*Session{
	return NewSessionWithModules(options,engine.ModuleOptions{})
}

// NewSessionWithModules grants source reads to the checker only; the VM
// receives validated bytecode initialization plans, not filesystem access.
func NewSessionWithModules(options vm.Options,modules engine.ModuleOptions)*Session{
	return &Session{types:engine.NewTypeSessionWithModules(modules),runtime:vm.NewSession(options)}
}

func moduleSources(session *engine.TypeSession)[]compiler.ModuleSource{
	snapshots:=session.CheckedModules()
	out:=make([]compiler.ModuleSource,len(snapshots))
	for i,snapshot:=range snapshots{out[i]=compiler.ModuleSource{Layout:snapshot.Layout,Checked:snapshot.Checked}}
	return out
}

func(s *Session) Execute(filename,source string)engine.Result{
	if s.failure!=nil{return engine.Result{Diagnostics:s.failure}}
	staged:=s.types.Fork()
	checked:=staged.Analyze(filename,source)
	if len(checked.Diagnostics)!=0{return engine.Result{Diagnostics:checked.Diagnostics}}
	next:=s.compiler
	program,reports:=next.CompileWithModules(checked,moduleSources(staged))
	if len(reports)!=0{return engine.Result{Diagnostics:reports}}
	result,accepted:=s.runtime.Append(program)
	if !accepted{return engine.Result{Diagnostics:result.Diagnostics}}
	s.compiler=next
	if err:=staged.ReconcileExecutedModules(next.ExecutedBindings(s.runtime.InitializedRootSlot),s.runtime.InitializedModules());err!=nil{
		s.failure=[]diagnostic.Diagnostic{{Kind:diagnostic.Kind("type"),Message:"VM session boundary: "+err.Error()}}
		return engine.Result{Diagnostics:s.failure}
	}
	s.types=staged
	return engine.Result{Value:result.Value,Diagnostics:result.Diagnostics}
}
