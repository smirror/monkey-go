package repl

import (
	"fmt"
	"io"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
)

const PROMPT = ">> "
const CONTINUATION_PROMPT = ".. "

// Start preserves the original API with a combined output stream.
func Start(in io.Reader, out io.Writer) {
	StartWithErrorWriter(in, out, out)
}

// StartWithErrorWriter sends diagnostics to errOut and all program output to out.
func StartWithErrorWriter(in io.Reader, out, errOut io.Writer) {
	Run(in, out, errOut)
}

// Run reports diagnostics and returns false if an IO failure stops the REPL.
// Syntax, macro and runtime errors do not terminate an interactive session.
func Run(in io.Reader, out, errOut io.Writer) bool {
	return RunWithModules(in, out, errOut, engine.ModuleOptions{})
}

// RunWithModules optionally grants access to source modules. The host owns
// the source provider; the REPL retains a single cache across submissions.
func RunWithModules(in io.Reader, out, errOut io.Writer, modules engine.ModuleOptions) bool {
	return RunWithOptions(in, out, errOut, engine.Options{Modules: modules})
}

// RunWithOptions permits an opt-in typed session. Input and program output
// share the REPL's streams just as in the dynamic compatibility mode.
func RunWithOptions(in io.Reader, out, errOut io.Writer, options engine.Options) bool {
	lines := programio.NewLines(in)
	options.Stdout, options.Stdin = out, lines
	return runWithExecution(lines, replSession{execution: engine.NewSession(options), out: out, errOut: errOut})
}

// RunWithVM selects the checked persistent bytecode backend. The same
// multiline input and diagnostic loop is shared with the interpreter.
func RunWithVM(in io.Reader, out, errOut io.Writer) bool {
	return RunWithVMModules(in, out, errOut, engine.ModuleOptions{})
}

func RunWithVMModules(in io.Reader, out, errOut io.Writer, modules engine.ModuleOptions) bool {
	lines := programio.NewLines(in)
	session := vmrepl.NewSessionWithModules(vm.Options{Stdout: out, Stdin: lines}, modules)
	return runWithExecution(lines, replSession{execution: session, out: out, errOut: errOut})
}

func runWithExecution(lines *programio.Lines, session replSession) bool {
	out := session.out
	var input strings.Builder
	for {
		source, done, err := nextREPLSource(lines, out, &input)
		if err != nil {
			session.reportIOError(err)
			return false
		}
		if !session.evaluateREPLSource(source) {
			return false
		}
		if done {
			return true
		}
	}
}

type replSession struct {
	execution interface {
		Execute(string, string) engine.Result
	}
	out, errOut io.Writer
	submission  int
}

func (s *replSession) evaluateREPLSource(source string) bool {
	if source == "" {
		return true
	}
	s.submission++
	name := fmt.Sprintf("<repl:%d>", s.submission)
	result := s.execution.Execute(name, source)
	if len(result.Diagnostics) != 0 {
		return s.printDiagnostics(result.Diagnostics)
	}
	return s.printValue(result.Value)
}

func (s *replSession) printDiagnostics(reports []diagnostic.Diagnostic) bool {
	if !s.writeDiagnosticHeading(reports[0].Kind) {
		return false
	}
	for _, report := range reports {
		if diagnostic.Write(s.errOut, report) != nil {
			return false
		}
	}
	return reports[0].Kind != diagnostic.IO
}

func (s *replSession) writeDiagnosticHeading(kind diagnostic.Kind) bool {
	if kind != diagnostic.Syntax {
		return true
	}
	_, err := io.WriteString(s.errOut, "parser errors:\n")
	return err == nil
}

func (s *replSession) printValue(value object.Object) bool {
	if value == nil {
		return true
	}
	if _, err := io.WriteString(s.out, value.Inspect()+"\n"); err != nil {
		s.reportIOError(err)
		return false
	}
	return true
}

func (s *replSession) reportIOError(err error) {
	_ = diagnostic.Write(s.errOut, diagnostic.Diagnostic{Kind: diagnostic.IO, Message: err.Error()})
}

const MONKEY_FACE = `            __,__
   .--.  .-"     "-.  .--.
  / .. \/  .-. .-.  \/ .. \
 | |  '|  /   Y   \  |'  | |
 | \   \  \ 0 | 0 /  /   / |
  \ '- ,\.-"""""""-./, -' /
   ''-' /_   ^ ^   _\ '-''
       |  \._   _./  |
       \   \ '~' /   /
        '._ '-=-' _.'
           '-----'
`
