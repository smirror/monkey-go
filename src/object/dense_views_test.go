package object

import (
	"math"
	"slices"
	"testing"
)

func denseTestTensor(t *testing.T,shape []int,values ...int64)*Tensor{
	t.Helper()
	data:=make([]Object,len(values))
	for i,v:=range values{data[i]=&Integer{Value:v}}
	out,ok:=NewTensor(shape,data)
	if !ok{t.Fatal("invalid test shape")}
	return out
}

func assertDenseValues(t *testing.T,v *Tensor,shape []int,values ...int64){
	t.Helper()
	if !slices.Equal(v.Shape(),shape)||v.Len()!=len(values){t.Fatal("wrong shape or length",v.Shape(),v.Len())}
	for i,want:=range values{
		got,ok:=v.FlatAt(i)
		if !ok||got.(*Integer).Value!=want{t.Fatalf("logical element %d: got %v want %d",i,got,want)}
	}
}

func TestDensePermutation(t *testing.T){
	base:=denseTestTensor(t,[]int{2,2,3},0,1,2,3,4,5,6,7,8,9,10,11)
	view,ok:=base.Transpose([]int64{-1,0,1})
	if !ok{t.Fatal("valid permutation rejected")}
	assertDenseValues(t,view,[]int{3,2,2},0,3,6,9,1,4,7,10,2,5,8,11)
	if &view.storage.data[0]!=&base.storage.data[0]{t.Fatal("permutation copied storage")}
	for _,axes:=range [][]int64{{0,1},{0,0,2},{0,1,3},{0,1,math.MinInt64}}{
		if _,ok:=base.Transpose(axes);ok{t.Fatal("invalid permutation accepted",axes)}
	}
}

func TestDenseSliceSharingAndCompaction(t *testing.T){
	base:=denseTestTensor(t,[]int{2,4},0,1,2,3,4,5,6,7)
	wide,ok:=base.SliceAxis(-1,1,4)
	if !ok{t.Fatal("slice rejected")}
	assertDenseValues(t,wide,[]int{2,3},1,2,3,5,6,7)
	if &wide.storage.data[0]!=&base.storage.data[0]{t.Fatal("large slice not shared")}
	tiny,ok:=wide.SliceAxis(1,-1,math.MaxInt64)
	if !ok{t.Fatal("nested slice rejected")}
	assertDenseValues(t,tiny,[]int{2,1},3,7)
	if len(tiny.storage.data)!=2{t.Fatal("small slice retained base")}
	empty,_:=wide.SliceAxis(1,2,1)
	assertDenseValues(t,empty,[]int{2,0})
	if len(empty.storage.data)!=0{t.Fatal("empty slice retained base")}
	if _,ok:=wide.SliceAxis(2,0,1);ok{t.Fatal("invalid axis accepted")}
}

func TestDenseBroadcastSnapshot(t *testing.T){
	base:=denseTestTensor(t,[]int{1,3},1,2,3)
	view,ok:=base.BroadcastTo([]int{2,3},100)
	if !ok{t.Fatal("broadcast rejected")}
	assertDenseValues(t,view,[]int{2,3},1,2,3,1,2,3)
	if &base.storage.data[0]!=&view.storage.data[0]||view.storage.strides[0]!=0{
		t.Fatal("broadcast did not share a zero-stride view")
	}
	changed,ok:=view.With(&Integer{99},0,1)
	if !ok{t.Fatal("broadcast update failed")}
	assertDenseValues(t,changed,[]int{2,3},1,99,3,1,2,3)
	assertDenseValues(t,view,[]int{2,3},1,2,3,1,2,3)
	assertDenseValues(t,base,[]int{1,3},1,2,3)
}

func TestDenseBroadcastShapeRules(t *testing.T){
	base:=denseTestTensor(t,[]int{1,3},1,2,3)
	for _,shape:=range [][]int{{3},{2,4},{-1,3},{100,3},{math.MaxInt,3}}{
		if _,ok:=base.BroadcastTo(shape,100);ok{t.Fatal("invalid broadcast accepted",shape)}
	}
	empty,ok:=base.BroadcastTo([]int{0,3},100)
	if !ok{t.Fatal("singleton to zero")}
	assertDenseValues(t,empty,[]int{0,3})
	if _,ok:=empty.BroadcastTo([]int{1,3},100);ok{t.Fatal("zero expanded to one")}
	scalar:=denseTestTensor(t,nil,42)
	out,ok:=scalar.BroadcastTo([]int{2,2},100)
	if !ok{t.Fatal("scalar broadcast")}
	assertDenseValues(t,out,[]int{2,2},42,42,42,42)
}

func TestDenseBroadcastReshapeAndSlice(t *testing.T){
	base:=denseTestTensor(t,[]int{1,2},10,20)
	view,_:=base.BroadcastTo([]int{3,2},100)
	transposed,_:=view.Transpose([]int64{1,0})
	flat,ok:=transposed.Reshape([]int{6})
	if !ok{t.Fatal("reshape of broadcast permutation")}
	assertDenseValues(t,flat,[]int{6},10,10,10,20,20,20)
	section,_:=transposed.SliceAxis(1,1,3)
	assertDenseValues(t,section,[]int{2,2},10,10,20,20)
	for _,i:=range []int{-1,section.Len()}{
		if _,ok:=section.FlatAt(i);ok{t.Fatal("invalid flat index")}
	}
}
