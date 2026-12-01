package evaluator

import (
	"fmt"
	"io"
	"monkey-go/builtin"
	"monkey-go/fileio"
	"monkey-go/diagnostic"
	"monkey-go/object"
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
	return object.NewEnvironmentWithBuiltins(map[string]*object.Builtin{
		"print": {
			Fn: func(values ...object.Object) object.Object {
				return writePrint(out, values)
			},
		},
		"args":       newArgsBuiltin(args),
		"read_file":  {Fn: builtin.ReadFile(access)},
		"write_file": {Fn: builtin.WriteFile(access)},
	})
}

func writePrint(out io.Writer, values []object.Object) object.Object {
	for _, value := range values {
		if _, err := fmt.Fprintln(out, value.Inspect()); err != nil {
			return &object.Error{Kind: diagnostic.IO, Message: err.Error()}
		}
	}
	return NULL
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
