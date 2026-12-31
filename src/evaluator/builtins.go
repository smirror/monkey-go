package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"os"
)

var builtins = map[string]*object.Builtin{
	"type":         {Fn: builtin.TypeOf},
	"int":          {Fn: builtin.Int},
	"float":        {Fn: builtin.Float},
	"string":       {Fn: builtin.String},
	"format":       {Fn: builtin.Format},
	"contains":     {Fn: builtin.Contains},
	"startsWith":   {Fn: builtin.StartsWith},
	"endsWith":     {Fn: builtin.EndsWith},
	"split":        {Fn: builtin.Split},
	"replace":      {Fn: builtin.Replace},
	"trim":         {Fn: builtin.Trim},
	"upper":        {Fn: builtin.Upper},
	"lower":        {Fn: builtin.Lower},
	"some":         {Fn: builtin.Some},
	"none":         {Fn: builtin.None},
	"is_some":      {Fn: builtin.IsSome},
	"unwrap_or":    {Fn: builtin.UnwrapOr},
	"ok":           {Fn: builtin.Ok},
	"err":          {Fn: builtin.Err},
	"is_ok":        {Fn: builtin.IsOK},
	"error_value":  {Fn: builtin.ErrorValue},
	"next":         {Fn: builtin.StreamNext},
	"close":        {Fn: builtin.StreamClose},
	"input":        {Fn: builtin.Input(nil, os.Stdout)},
	"import":       {Fn: builtin.Import(nil), TraceCall: true},
	"get":          {Fn: builtin.Get},
	"shape":        {Fn: builtin.MatrixShape},
	"to_array":     {Fn: builtin.MatrixToArray},
	"flatten":      {Fn: builtin.FlattenSequence},
	"to_matrix":    {Fn: builtin.ArrayToMatrix},
	"transpose":    {Fn: builtin.MatrixTranspose},
	"dense_rank":   {Fn: builtin.DenseRank},
	"dense_size":   {Fn: builtin.DenseSize},
	"slice_axis":   {Fn: builtin.DenseSliceAxis},
	"broadcast_to": {Fn: builtin.TensorBroadcastTo},
	"reshape":      {Fn: builtin.TensorReshape},
	"reverse":      {Fn: builtin.Reverse},
	"keys":         {Fn: builtin.Keys},
	"entries":      {Fn: builtin.Entries},
	"enumerate":    {Fn: builtin.Enumerate},
	"zip":          {Fn: builtin.Zip},
	"remove":       {Fn: builtin.Remove},
	"merge":        {Fn: builtin.Merge},
	"values":       {Fn: builtin.Values},
	"range":        {Fn: builtin.Range},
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

func init() {
	builtin.RegisterIO(builtins, fileio.Access{}, nil)
}
