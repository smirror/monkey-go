package builtin

import (
	"math"
	"monkey-go/src/object"
)

func shapeArray(shape []int)*object.Array{
	values:=make([]object.Object,len(shape))
	for i,n:=range shape{values[i]=&object.Integer{Value:int64(n)}}
	return &object.Array{Elements:values}
}
func ToTensor(args ...object.Object)object.Object{
	return matrixUnary("to_tensor",args,func(m *object.Matrix)object.Object{return m.ToTensor()})
}
func MatrixTranspose(args ...object.Object)object.Object{
	if len(args)>0{
		if t,ok:=args[0].(*object.Tensor);ok{return tensorTranspose(t,args[1:])}
	}
	return matrixUnary("transpose",args,func(m *object.Matrix)object.Object{return m.Transpose()})
}
func tensorTranspose(t *object.Tensor,args []object.Object)object.Object{
	if len(args)!=1{return runtimeError("Tensor.transpose requires one axis permutation")}
	axes,ok:=integerCoordinates(args[0])
	if !ok{return runtimeError("axis permutation must be an array of integers")}
	out,ok:=t.Transpose(axes)
	if !ok{return runtimeError("invalid tensor axis permutation")}
	return out
}
func integerCoordinates(value object.Object)([]int64,bool){
	array,ok:=value.(*object.Array)
	if !ok{return nil,false}
	out:=make([]int64,array.Len())
	for i:=range out{
		v,_:=array.At(int64(i))
		n,ok:=v.(*object.Integer)
		if !ok{return nil,false}
		out[i]=n.Value
	}
	return out,true
}
func tensorGet(t *object.Tensor,args []object.Object)object.Object{
	if len(args)!=1{return runtimeError("get(Tensor, indices) requires an array of coordinates")}
	coords,ok:=integerCoordinates(args[0])
	if !ok{return runtimeError("tensor coordinates must be an array of integers")}
	v,present:=t.At(coords...)
	if !present{return &object.Option{}}
	return presentElement(v)
}
func TensorReshape(args ...object.Object)object.Object{
	if len(args)!=2{return runtimeError("reshape requires a Tensor and a shape")}
	t,ok:=args[0].(*object.Tensor)
	if !ok{return runtimeError("reshape requires TENSOR")}
	dimensions,ok:=integerCoordinates(args[1])
	if !ok{return runtimeError("shape must be an array of integers")}
	shape:=make([]int,len(dimensions))
	for i,n:=range dimensions{
		if n<0||n>int64(math.MaxInt){return Err(&object.String{Value:"invalid tensor dimension"})}
		shape[i]=int(n)
	}
	view,ok:=t.Reshape(shape)
	if !ok{return Err(&object.String{Value:"tensor shape mismatch or overflow"})}
	return Ok(view)
}
