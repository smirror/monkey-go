// Package methods defines the source-facing names of intrinsic methods.
// Their static and runtime rules share operation identities, never lexical
// lookup of the old free-function name.
package methods

// The operation names are internal implementation keys, not public globals.
var operations = map[string]string{
	"get": "get",
	"len": "len",
	"first": "first",
	"last": "last",
	"rest": "rest",
	"push": "push",
	"reverse": "reverse",
	"keys": "keys",
	"entries": "entries",
	"values": "values",
	"map": "map",
	"iter": "iter",
	"collect": "collect",
	"take": "take",
	"filter": "filter",
	"sort": "sort",
	"shape": "shape",
	"toArray": "to_array",
	"toMatrix": "to_matrix",
	"toTensor": "to_tensor",
	"transpose": "transpose",
	"reshape": "reshape",
	"rank": "dense_rank",
	"sliceAxis": "slice_axis",
	"broadcastTo": "broadcast_to",
	"split": "split",
	"replace": "replace",
	"trim": "trim",
	"upper": "upper",
	"lower": "lower",
	"isSome": "is_some",
	"unwrapOr": "unwrap_or",
	"isOk": "is_ok",
	"errorValue": "error_value",
	"andThen": "and_then",
	"orElse": "or_else",
	"read": "read_ref",
	"write": "write_ref",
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
