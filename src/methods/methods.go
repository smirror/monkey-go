// Package methods defines the source-facing names of intrinsic methods.
// Their static and runtime rules share operation identities, never lexical
// lookup of the old free-function name.
package methods

// The operation names are internal implementation keys, not public globals.
var operations = map[string]string{
	"get":         "get",
	"len":         "len",
	"first":       "first",
	"last":        "last",
	"rest":        "rest",
	"push":        "push",
	"reverse":     "reverse",
	"keys":        "keys",
	"entries":     "entries",
	"remove":      "remove",
	"merge":       "merge",
	"values":      "values",
	"map":         "map",
	"mapErr":      "map_err",
	"fold":        "fold",
	"find":        "find",
	"any":         "any",
	"all":         "all",
	"iter":        "iter",
	"enumerate":   "enumerate",
	"zip":         "zip",
	"flatMap":     "flatMap",
	"collect":     "collect",
	"next":        "next",
	"close":       "close",
	"use":         "use",
	"take":        "take",
	"filter":      "filter",
	"sort":        "sort",
	"shape":       "shape",
	"toArray":     "to_array",
	"flatten":     "flatten",
	"toMatrix":    "to_matrix",
	"transpose":   "transpose",
	"reshape":     "reshape",
	"rank":        "dense_rank",
	"size":        "dense_size",
	"sliceAxis":   "slice_axis",
	"broadcastTo": "broadcast_to",
	"sum":         "dense_sum",
	"min":         "dense_min",
	"max":         "dense_max",
	"matmul":      "dense_matmul",
	"add":         "dense_add",
	"sub":         "dense_sub",
	"mul":         "dense_mul",
	"div":         "dense_div",
	"format":      "format",
	"contains":    "contains",
	"startsWith":  "startsWith",
	"endsWith":    "endsWith",
	"split":       "split",
	"replace":     "replace",
	"trim":        "trim",
	"upper":       "upper",
	"lower":       "lower",
	"isSome":      "is_some",
	"unwrapOr":    "unwrap_or",
	"isOk":        "is_ok",
	"errorValue":  "error_value",
	"andThen":     "and_then",
	"orElse":      "or_else",
}

func Operation(name string) (string, bool) {
	op, ok := operations[name]
	return op, ok
}

func IsIntrinsicOperation(name string) bool {
	for _, op := range operations {
		if op == name {
			return true
		}
	}
	return false
}

// DenseNumeric identifies arithmetic operations that require the checked
// receiver element descriptor, including when an operand is empty.
func DenseNumeric(op string) bool {
	switch op {
	case "dense_sum", "dense_min", "dense_max", "dense_matmul", "dense_add", "dense_sub", "dense_mul", "dense_div":
		return true
	default:
		return false
	}
}

// TypedSequence operations restore the physical representation of the checked result.
func TypedSequence(op string) bool {
	switch op {
	case "reshape", "broadcast_to":
		return true
	default:
		return DenseNumeric(op)
	}
}
