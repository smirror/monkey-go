package compiler

import (
	"monkey-go/src/types"
	"slices"
)

// Array is the canonical rank-one type and remains supported. Other
// Tensor representations, including nested values, require the interpreter.
func containsUnsupportedTensor(t *types.Type)bool {
	return containsTensorType(t,make(map[types.ID]bool))
}

func containsTensorType(t *types.Type,seen map[types.ID]bool)bool {
	if t==nil || seen[t.ID()]{return false}
	seen[t.ID()]=true
	switch t.Kind(){
	case types.Tensor:
		return true
	case types.Defined:
		return containsTensorType(t.DefinedBase(),seen)
	default:
		return tensorTypeChildren(t,seen)
	}
}

func tensorTypeChildren(t *types.Type,seen map[types.ID]bool)bool {
	if slices.ContainsFunc(t.Arguments(),func(arg *types.Type)bool{return containsTensorType(arg,seen)}){
		return true
	}
	return slices.ContainsFunc(t.Parameters(),func(param types.Parameter)bool{return containsTensorType(param.Type,seen)})
}
