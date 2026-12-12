package object

import (
	"fmt"
	"slices"
)

const TENSOR_OBJ ObjectType = "TENSOR"

// Tensor has a runtime rank (including rank zero) and immutable storage.
type Tensor struct {storage denseStorage}

func NewTensor(shape []int,values []Object)(*Tensor,bool){
	s,ok:=newDense(shape,values)
	if !ok{return nil,false}
	return &Tensor{s},true
}
func(t *Tensor)Type()ObjectType{return TENSOR_OBJ}
func(t *Tensor)Shape()[]int{return slices.Clone(t.storage.shape)}
func(t *Tensor)At(coords ...int64)(Object,bool){return t.storage.at(coords...)}
func(t *Tensor)With(value Object,coords ...int64)(*Tensor,bool){
	s,ok:=t.storage.with(value,coords...)
	if !ok{return nil,false}
	return &Tensor{s},true
}
func(t *Tensor)Reshape(shape []int)(*Tensor,bool){
	s,ok:=t.storage.reshape(shape)
	if !ok{return nil,false}
	return &Tensor{s},true
}
func(t *Tensor)Inspect()string{
	return fmt.Sprintf("Tensor(shape=%v, values=%s)",t.Shape(),(&Array{Elements:t.storage.materialize()}).Inspect())
}
