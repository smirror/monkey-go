package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"os"
)

var builtins = map[string]*object.Builtin{
	"type":        {Fn: builtin.TypeOf},
	"int":         {Fn: builtin.Int},
	"float":       {Fn: builtin.Float},
	"string":      {Fn: builtin.String},
	"split":       {Fn: builtin.Split},
	"replace":     {Fn: builtin.Replace},
	"trim":        {Fn: builtin.Trim},
	"upper":       {Fn: builtin.Upper},
	"lower":       {Fn: builtin.Lower},
	"some":        {Fn: builtin.Some},
	"ref":         {Fn: builtin.Ref},
	"read_ref":    {Fn: builtin.ReadRef},
	"write_ref":   {Fn: builtin.WriteRef},
	"none":        {Fn: builtin.None},
	"is_some":     {Fn: builtin.IsSome},
	"unwrap_or":   {Fn: builtin.UnwrapOr},
	"ok":          {Fn: builtin.Ok},
	"err":         {Fn: builtin.Err},
	"is_ok":       {Fn: builtin.IsOK},
	"error_value": {Fn: builtin.ErrorValue},
	"read_file":   {Fn: builtin.ReadFile(fileio.Access{})},
	"write_file":  {Fn: builtin.WriteFile(fileio.Access{})},
	"input":       {Fn: builtin.Input(nil, os.Stdout)},
	"import":      {Fn: builtin.Import(nil), TraceCall: true},
	"get":         {Fn: builtin.Get},
	"shape":       {Fn: builtin.MatrixShape},
	"to_array":    {Fn: builtin.MatrixToArray},
	"to_matrix":   {Fn: builtin.ArrayToMatrix},
	"to_tensor": {Fn: builtin.ToTensor},
	"transpose": {Fn: builtin.MatrixTranspose},
	"dense_rank": {Fn: builtin.DenseRank},
	"slice_axis": {Fn: builtin.DenseSliceAxis},
	"broadcast_to": {Fn: builtin.TensorBroadcastTo},
	"reshape": {Fn: builtin.TensorReshape},
	"reverse":     {Fn: builtin.Reverse},
	"keys":        {Fn: builtin.Keys},
	"entries": {Fn: builtin.Entries},
	"values":      {Fn: builtin.Values},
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
				return &object.Integer{Value: int64(arg.Len())}
			case *object.Tuple:
				return &object.Integer{Value: int64(len(arg.Elements))}
			case *object.HashMap:
				return &object.Integer{Value: int64(len(arg.Pairs))}
			case *object.String:
				return &object.Integer{Value: int64(len([]rune(arg.Value)))}
			default:
				return newError("argument to `len` not supported %s", arg.Type())
			}
		},
	},
	"first": {Fn: builtin.First},
	"last":  {Fn: builtin.Last},
	"rest":  {Fn: builtin.Rest},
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

			return args[0].(*object.Array).Push(args[1])
		},
	},
	"args": newArgsBuiltin(nil),
	"print": {
		Fn: func(args ...object.Object) object.Object {
			return writePrint(os.Stdout, args)
		},
	},
}
