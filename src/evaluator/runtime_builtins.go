package evaluator

import (
	"fmt"
	"io"
	"monkey-go/src/builtin"
	"monkey-go/src/diagnostic"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"slices"
)

// NewRuntimeEnvironment creates an isolated interpreter environment with
// process-independent output and program arguments. Builtins remain shadowable
// by ordinary declarations, but cannot be reassigned without a binding.
func NewRuntimeEnvironment(out io.Writer, args []string) *object.Environment {
	return NewRuntimeEnvironmentWithFiles(out, args, fileio.Access{})
}

// NewRuntimeEnvironmentWithFiles adds session-local file capabilities.
func NewRuntimeEnvironmentWithFiles(out io.Writer, args []string, access fileio.Access) *object.Environment {
	return NewRuntimeEnvironmentWithOptions(RuntimeOptions{Out: out, Args: args, Files: access})
}

// RuntimeOptions contains the explicitly supplied session capabilities.
type RuntimeOptions struct {
	Out    io.Writer
	Args   []string
	Files  fileio.Access
	Stdin  *programio.Lines
	Import func(string) object.Object
	ExperimentalArrayStorage object.ArrayStorageMode
}

func NewRuntimeEnvironmentWithOptions(options RuntimeOptions) *object.Environment {
	env:=object.NewEnvironmentWithBuiltins(map[string]*object.Builtin{
		"print": {
			Fn: func(values ...object.Object) object.Object {
				return writePrint(options.Out, values)
			},
		},
		"args":       newArgsBuiltin(options.Args),
		"read_file":  {Fn: builtin.ReadFile(options.Files)},
		"write_file": {Fn: builtin.WriteFile(options.Files)},
		"input_stream": {Fn: builtin.InputStream(options.Stdin)},
		"input":      {Fn: builtin.Input(options.Stdin, options.Out)},
		"import":     {Fn: builtin.Import(options.Import), TraceCall: true},
	})
	env.SetExperimentalArrayStorage(options.ExperimentalArrayStorage)
	return env
}

// PrintValues implements the same output contract for both execution backends.
func PrintValues(out io.Writer, values []object.Object) object.Object {
	return writePrint(out, values)
}

// ProgramArgsBuiltin captures a private copy of the explicit program arguments.
func ProgramArgsBuiltin(args []string) *object.Builtin {
	return newArgsBuiltin(args)
}

func writePrint(out io.Writer, values []object.Object) object.Object {
	for _, value := range values {
		if _, err := fmt.Fprintln(out, value.Inspect()); err != nil {
			return &object.Error{Kind: diagnostic.IO, Message: err.Error()}
		}
	}
	return UNIT
}

func newArgsBuiltin(args []string) *object.Builtin {
	captured := slices.Clone(args)
	return &object.Builtin{Fn: func(values ...object.Object) object.Object {
		if len(values) != 0 {
			return newError("wrong number of arguments to `args`. got=%d, want=0", len(values))
		}
		elements := make([]object.Object, len(captured))
		for i, arg := range captured {
			elements[i] = &object.String{Value: arg}
		}
		return &object.Array{Elements: elements}
	}}
}
