package effects

// Classify single I/O effects by resolved operation, never the user's spelling.
var builtinIO = map[string]Kind{
	"args": Arguments, "print": Stdout,
	"inputStream": Stdin, "input_stream": Stdin,
	"readFile": FileRead, "read_file": FileRead, "fsReadBytes": FileRead,
	"writeFile": FileWrite, "write_file": FileWrite, "fsWriteBytes": FileWrite,
}

// builtinEffects describes direct effects, not those of function arguments.
// Pass only a resolved builtin binding name or internal intrinsic operation.
func builtinEffects(name string) []Kind {
	if effect, ok := builtinIO[name]; ok {
		return []Kind{effect}
	}
	switch name {
	case "hostCallI64":
		// No dedicated clock or random primitives exist yet. An opaque host
		// callback may consult either or mutate external state. Its string
		// selector is not an effects contract, so keep Unknown as well.
		return []Kind{Clock, Random, StateRead, StateWrite, Unknown}
	case "input":
		return []Kind{Stdin, Stdout} // optional prompt
	case "close", "use":
		return []Kind{Stdin, StateWrite}
	case "next", "collect":
		// collect may consume a Stream. Either can force callbacks stored
		// in a pipeline supplied by a caller, not visible as arguments.
		return []Kind{Stdin, StateWrite, Unknown}
	case "fold", "find", "any", "all":
		return []Kind{Unknown} // likewise for deferred iterator stages
	}
	return builtinValueEffects(name)
}

func builtinValueEffects(name string) []Kind {
	switch name {
	case "int", "float", "range", "dense_sum", "dense_matmul", "dense_add", "dense_sub", "dense_mul", "dense_div":
		return []Kind{ArithmeticFailure}
	case "type", "string", "format", "contains", "startsWith", "endsWith", "split", "replace", "trim", "upper", "lower",
		"some", "none", "is_some", "unwrap_or", "ok", "err", "is_ok", "error_value",
		"get", "len", "first", "last", "rest", "push", "reverse", "keys", "entries", "remove", "merge", "values",
		"shape", "to_array", "flatten", "to_matrix", "transpose", "dense_rank", "dense_size", "slice_axis",
		"broadcast_to", "reshape", "dense_min", "dense_max", "iter", "take", "enumerate", "zip":
		return nil
	case "mathSqrt", "mathLog", "mathSin", "mathCos", "mathTan", "mathPow",
		"bytesEncodeUTF8", "bytesDecodeUTF8", "bytesSHA256", "csvDecode", "csvEncode", "jsonDecode", "jsonEncode",
		"regexIsMatch", "regexCaptures", "regexReplaceFirst", "timeParseDate", "timeParseInstant", "timeFormatInstant":
		return nil // errors returned as Result values
	}
	if callbackBuiltin(name) {
		return nil
	}
	// Includes imports without a checked namespace.
	return []Kind{Unknown}
}

// Link function arguments even when the callback runs only on demand.
func callbackBuiltin(name string) bool {
	switch name {
	case "map", "map_err", "filter", "sort", "and_then", "or_else", "use",
		"flatMap", "Iterator.unfold", "fold", "find", "any", "all":
		return true
	}
	return false
}
