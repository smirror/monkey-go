package typecheck

import "monkey-go/src/types"

const missingValueHint = "; handle None with match before using this value"

func canBeAbsent(t *types.Type) bool {
	if t.Kind() != types.Union {
		return false
	}
	for _, member := range t.Arguments() {
		if member.Kind() == types.None {
			return true
		}
	}
	return false
}

func operatorHint(left, right *types.Type) string {
	if canBeAbsent(left) || canBeAbsent(right) {
		return missingValueHint
	}
	if !types.Concrete(left) || !types.Concrete(right) {
		return "; annotate ambiguous operands"
	}
	return ""
}

func callHint(t *types.Type) string {
	if canBeAbsent(t) {
		return missingValueHint
	}
	if t.Kind() == types.Variable {
		return "; annotate callable parameters"
	}
	return ""
}

func indexHint(t *types.Type) string {
	if t.IsModuleNamespace() {
		return "; access module exports with .name"
	}
	return ""
}

func inferenceHint(t *types.Type) string {
	switch t.Kind() {
	case types.Array:
		return "annotate the array element type"
	case types.HashMap:
		return "annotate the HashMap key and value types"
	default:
		return "provide an annotation"
	}
}
