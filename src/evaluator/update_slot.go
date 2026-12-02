package evaluator

import (
	"maps"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"slices"
)

// The setter closes over the original container. Rebuilding the path only
// after successful RHS evaluation avoids mutating any aliased value.
type updateSlot struct {
	old object.Object
	replace func(object.Object) object.Object
}

func indexedSlot(parent,index object.Object,insert bool)(updateSlot,object.Object){
	switch container:=parent.(type){
	case *object.Array:
		return arrayUpdateSlot(container,index)
	case *object.HashMap:
		return hashUpdateSlot(container,index,insert)
	default:
		return updateSlot{},newError("indexed update requires ARRAY or HASHMAP")
	}
}

func arrayUpdateSlot(array *object.Array,index object.Object)(updateSlot,object.Object){
	number,ok:=index.(*object.Integer)
	if !ok{
		return updateSlot{},newError("array index must be INTEGER, got %s",index.Type())
	}
	position,ok:=sequence.Position(len(array.Elements),number.Value)
	if !ok{
		return updateSlot{},newError("array update index out of range")
	}
	old:=array.Elements[position]
	if !validUpdateValue(old){
		return updateSlot{},newError("invalid stored value in update path")
	}
	return updateSlot{old:old,replace:func(value object.Object)object.Object{
		elements:=slices.Clone(array.Elements)
		elements[position]=value
		return &object.Array{Elements:elements}
	}},nil
}

func hashUpdateSlot(hash *object.HashMap,index object.Object,insert bool)(updateSlot,object.Object){
	key,ok:=index.(object.Hashable)
	if !ok{
		return updateSlot{},newError("unusable as hash key: %s",index.Type())
	}
	id:=key.HashKey()
	pair,present:=hash.Pairs[id]
	if present {
		if !validUpdateValue(pair.Value){
			return updateSlot{},newError("invalid stored value in update path")
		}
	} else if !insert {
		return updateSlot{},newError("missing HashMap key in update path")
	} else {
		pair.Key=index
	}
	return updateSlot{old:pair.Value,replace:func(value object.Object)object.Object{
		pairs:=maps.Clone(hash.Pairs)
		if pairs==nil{
			pairs=make(map[object.HashKey]object.HashPair)
		}
		pairs[id]=object.HashPair{Key:pair.Key,Value:value}
		return &object.HashMap{Pairs:pairs}
	}},nil
}

func validUpdateValue(value object.Object)bool{
	return value!=nil && value.Type()!=object.NULL_OBJ
}
