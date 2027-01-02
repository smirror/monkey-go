package builtin

import (
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"monkey-go/src/programio"
)

// RegisterIO binds both spellings to the same grants and input cursor.
func RegisterIO(functions map[string]*object.Builtin, files fileio.Access, lines *programio.Lines) {
	for _, name := range []string{"readFile", "read_file"} {
		functions[name] = &object.Builtin{Fn: readFile(name, files)}
	}
	for _, name := range []string{"writeFile", "write_file"} {
		functions[name] = &object.Builtin{Fn: writeFile(name, files)}
	}
	for _, name := range []string{"inputStream", "input_stream"} {
		functions[name] = &object.Builtin{Fn: inputStream(name, lines)}
	}
}

// ReadFile and WriteFile close over an explicitly granted capability. A nil
// or zero grant is denied without touching the filesystem.
func ReadFile(access fileio.Access) object.BuiltinFunction {
	return readFile("read_file", access)
}

func readFile(name string, access fileio.Access) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		return transformStringResult(name, args, access.ReadText)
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
	return writeFile("write_file", access)
}

func writeFile(name string, access fileio.Access) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		return applyStrings(name, 2, args, func(values []string) object.Object {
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
			return runtimeError("writeBytes requires a path and Array<u8>")
		}
		path, ok := args[0].(*object.String)
		if !ok {
			return stringArgumentError("writeBytes", 1, args[0])
		}
		size := 0
		if items, ok := args[1].(*object.Array); ok && items != nil {
			size = items.Len()
		}
		if failure := access.CheckByteWrite(path.Value, size); failure != "" {
			return fileResult(nil, failure)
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
