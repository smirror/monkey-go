package evaluator

import (
	"monkey-go/builtin"
	"monkey-go/object"
	"os"
)

var builtins = map[string]*object.Builtin{
	"type":      {Fn: builtin.TypeOf},
	"int":       {Fn: builtin.Int},
	"float":     {Fn: builtin.Float},
	"string":    {Fn: builtin.String},
	"split":     {Fn: builtin.Split},
	"replace":   {Fn: builtin.Replace},
	"trim":      {Fn: builtin.Trim},
	"upper":     {Fn: builtin.Upper},
	"lower":     {Fn: builtin.Lower},
	"some":      {Fn: builtin.Some},
	"none":      {Fn: builtin.None},
	"is_some":   {Fn: builtin.IsSome},
	"unwrap_or": {Fn: builtin.UnwrapOr},
	"range": {
		Fn: func(args ...object.Object) object.Object {
			if len(args) < 1 || len(args) > 3 {
				return newError("wrong number of arguments to `range`. got=%d, want=1..3", len(args))
			}
			values := make([]int64, len(args))
			for i, arg := range args {
				n, ok := arg.(*object.Integer)
				if !ok {
					return newError("argument %d to `range` must be INTEGER, got %s", i+1, arg.Type())
				}
				values[i] = n.Value
			}

			start, stop, step := int64(0), values[0], int64(1)
			if len(values) >= 2 {
				start, stop = values[0], values[1]
			}
			if len(values) == 3 {
				step = values[2]
			}
			if step == 0 {
				return newError("range step cannot be zero")
			}
			return &object.Range{Start: start, Stop: stop, Step: step}
		},
	},
	"len": {
		Fn: func(args ...object.Object) object.Object {
			if len(args) != 1 {
				return newError("wrong number of arguments. got=%d, want=1",
					len(args))
			}

			switch arg := args[0].(type) {
			case *object.Array:
				return &object.Integer{Value: int64(len(arg.Elements))}
			case *object.String:
				return &object.Integer{Value: int64(len([]rune(arg.Value)))}
			default:
				return newError("argument to `len` not supported %s", arg.Type())
			}
		},
	},
	"first": &object.Builtin{
		Fn: func(args ...object.Object) object.Object {
			if len(args) != 1 {
				return newError("wrong number of arguments. got=%d, want=1",
					len(args))
			}
			if args[0].Type() != object.ARRAY_OBJ {
				return newError("argument to `first` must be ARRAY, got %s",
					args[0].Type())
			}

			arr := args[0].(*object.Array)
			if len(arr.Elements) > 0 {
				return arr.Elements[0]
			}

			return NULL
		},
	},
	"last": &object.Builtin{
		Fn: func(args ...object.Object) object.Object {
			if len(args) != 1 {
				return newError("wrong number of arguments. got=%d, want=1",
					len(args))
			}
			if args[0].Type() != object.ARRAY_OBJ {
				return newError("argument to `last` must be ARRAY, got %s",
					args[0].Type())
			}

			arr := args[0].(*object.Array)
			length := len(arr.Elements)
			if length > 0 {
				return arr.Elements[length-1]
			}

			return NULL
		},
	},
	"rest": &object.Builtin{
		Fn: func(args ...object.Object) object.Object {
			if len(args) != 1 {
				return newError("wrong number of arguments. got=%d, want=1",
					len(args))
			}
			if args[0].Type() != object.ARRAY_OBJ {
				return newError("argument to `rest` must be ARRAY, got %s",
					args[0].Type())
			}

			arr := args[0].(*object.Array)
			length := len(arr.Elements)
			if length > 0 {
				newElements := make([]object.Object, length-1)
				copy(newElements, arr.Elements[1:length])
				return &object.Array{Elements: newElements}
			}

			return NULL
		},
	},
	"push": &object.Builtin{
		Fn: func(args ...object.Object) object.Object {
			if len(args) != 2 {
				return newError("wrong number of arguments. got=%d, want=2",
					len(args))
			}
			if args[0].Type() != object.ARRAY_OBJ {
				return newError("argument to `push` must be ARRAY, got %s",
					args[0].Type())
			}

			arr := args[0].(*object.Array)
			length := len(arr.Elements)

			newElements := make([]object.Object, length+1)
			copy(newElements, arr.Elements)
			newElements[length] = args[1]

			return &object.Array{Elements: newElements}
		},
	},
	"args": newArgsBuiltin(nil),
	"print": {
		Fn: func(args ...object.Object) object.Object {
			return writePrint(os.Stdout, args)
		},
	},
}
