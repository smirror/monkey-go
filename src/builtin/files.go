package builtin

import (
	"monkey-go/src/fileio"
	"monkey-go/src/object"
)

// ReadFile and WriteFile close over an explicitly granted capability. A nil
// or zero grant is denied without touching the filesystem.
func ReadFile(access fileio.Access) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		return transformStringResult("read_file", args, access.ReadText)
	}
}

func transformStringResult(name string, args []object.Object, read func(string) (string, fileio.Failure)) object.Object {
	return unary(name, args, func(value object.Object) object.Object {
		path, ok := value.(*object.String)
		if !ok {
			return stringArgumentError(name, 1, value)
		}
		text, failure := read(path.Value)
		return fileResult(&object.String{Value: text}, failure)
	})
}

func WriteFile(access fileio.Access) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		return applyStrings("write_file", 2, args, func(values []string) object.Object {
			n, failure := access.WriteText(values[0], values[1])
			return fileResult(&object.Integer{Value: int64(n)}, failure)
		})
	}
}

func fileResult(value object.Object, failure fileio.Failure) object.Object {
	if failure != "" {
		return Err(&object.String{Value: string(failure)})
	}
	return Ok(value)
}
