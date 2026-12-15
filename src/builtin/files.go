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

func ReadBytes(access fileio.Access) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		return unary("readBytes", args, func(v object.Object) object.Object {
			path, ok := v.(*object.String)
			if !ok {
				return stringArgumentError("readBytes", 1, v)
			}
			data, failure := access.ReadBytes(path.Value)
			if failure != "" {
				return fileResult(nil, failure)
			}
			return Ok(byteArray(data))
		})
	}
}

func WriteBytes(access fileio.Access) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		if len(args) != 2 {
			return runtimeError("writeBytes requires a path and Array[u8]")
		}
		path, ok := args[0].(*object.String)
		if !ok {
			return stringArgumentError("writeBytes", 1, args[0])
		}
		if access.Root == nil || !access.Write {
			return fileResult(nil, fileio.Denied)
		}
		return withBytes(func(data []byte) object.Object {
			n, failure := access.WriteBytes(path.Value, data)
			return fileResult(&object.Integer{Value: int64(n)}, failure)
		})(args[1])
	}
}

func fileResult(value object.Object, failure fileio.Failure) object.Object {
	if failure != "" {
		return Err(&object.String{Value: string(failure)})
	}
	return Ok(value)
}
