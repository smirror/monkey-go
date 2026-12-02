package builtin

import (
	"io"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"unicode/utf8"
)

// Input reads one line, returning Ok(Some(text)), Ok(None) at EOF, or an
// Err with a stable failure code. A nil input capability denies access.
func Input(lines *programio.Lines, out io.Writer) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		prompt, err := inputPrompt(args)
		if err != nil {
			return err
		}
		if lines == nil {
			return inputFailure("input_unavailable")
		}
		return readInput(lines, out, prompt)
	}
}

func inputPrompt(args []object.Object) (string, *object.Error) {
	switch len(args) {
	case 0:
		return "", nil
	case 1:
		value, ok := args[0].(*object.String)
		if !ok {
			return "", runtimeError("argument to `input` must be STRING, got %s", args[0].Type())
		}
		return value.Value, nil
	default:
		return "", runtimeError("wrong number of arguments to `input`. got=%d, want=0..1", len(args))
	}
}

func readInput(lines *programio.Lines, out io.Writer, prompt string) object.Object {
	if !writePrompt(out, prompt) {
		return inputFailure("io_error")
	}
	line, present, err := lines.Next()
	if err != nil {
		return inputFailure("io_error")
	}
	return lineResult(line, present)
}

func lineResult(line string, present bool) object.Object {
	if !present {
		return Ok(None())
	}
	if !utf8.ValidString(line) {
		return inputFailure("invalid_utf8")
	}
	return Ok(Some(&object.String{Value: line}))
}

func writePrompt(out io.Writer, prompt string) bool {
	if prompt == "" {
		return true
	}
	n, err := io.WriteString(out, prompt)
	return err == nil && n == len(prompt)
}

func inputFailure(code string) object.Object {
	return Err(&object.String{Value: code})
}
