package compiler

import "monkey-go/src/types"

// Array is the canonical rank-one type and remains supported. Tensor
// (including rank zero and fixed rank >=3) is not a VM representation.
// Check nested types too: otherwise coercion could silently compile an
// Array or a closure that returns Array instead of a dynamic Tensor.
func containsUnsupportedTensor(t *types.Type)bool {
	return containsTensorType(t,make(map[types.ID]bool))
}

func containsTensorType(t *types.Type,seen map[types.ID]bool)bool {
	if t==nil{return false}
	if t.Kind()==types.Tensor{return true}
	if seen[t.ID()]{return false}
	seen[t.ID()]=true
	if t.Kind()==types.Defined{return containsTensorType(t.DefinedBase(),seen)}
	for _,arg:=range t.Arguments(){
		if containsTensorType(arg,seen){return true}
	}
	for _,param:=range t.Parameters(){
		if containsTensorType(param.Type,seen){return true}
	}
	return false
}
