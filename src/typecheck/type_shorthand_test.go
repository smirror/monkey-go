package typecheck_test

import "testing"

func TestCollectionTypeShorthandIdentity(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{`let a:[i64]=[42]; let b:Array<i64>=a; b`,"Array<i64>"},
		{`let a:Tensor<i64,1>=[42]; let b:[i64]=a; b`,"Array<i64>"},
		{`let a:Tensor<i64,2>=[1;2]; let b:[i64;]=a; b`,"Matrix<i64>"},
		{`alias Grid<T>=Tensor<T,2>; let a:Grid<i64>=[1;2]; a`,"Matrix<i64>"},
		{`fn id<T>(x:Tensor<T,1>)->Tensor<T,1>{x}; id([42])`,"Array<i64>"},
		{`fn id<T>(x:T)->T{x}; id<Tensor<i64,2>>([1;2])`,"Matrix<i64>"},
		{`let a:[i64;]=[1,2;3,4]; let b:Matrix<i64>=a; b`,"Matrix<i64>"},
		{`let a:Matrix<i64>=[1;2]; let b:[i64;]=a; b`,"Matrix<i64>"},
		{`fn id<T>(x:T)->T{x}; id<[i64;]>([1;2])`,"Matrix<i64>"},
		{`alias Grid<T>=[T;]; let a:Grid<i64>=[1;2]; a`,"Matrix<i64>"},
		{`let a:[[i64;]]=[[1;2]]; a`,"Array<Matrix<i64>>"},
		{`let a:[i64;]?=some([1;2]); a`,"Option<Matrix<i64>>"},
		{`let a:{String:[i64?]}={"a":[some(42)]}; let b:HashMap<String,Array<Option<i64>>>=a; b`,"HashMap<String,Array<Option<i64>>>"},
		{`let a:(i64,Bool)=(42,true); let b:Tuple<i64,Bool>=a; b`,"Tuple<i64,Bool>"},
		{`let a:(i64,)=(42,); a`,"Tuple<i64>"},
		{`let a:i64??=some(some(42)); a`,"Option<Option<i64>>"},
		{`fn id<T>(x:T)->T{x}; id<[i64]>([42])`,"Array<i64>"},
		{`fn id<T>(x:T)->T{x}; id<{String:i64}>({"a":42})`,"HashMap<String,i64>"},
		{`fn id<T>(x:T)->T{x}; id<(i64,Bool)>((42,true))`,"Tuple<i64,Bool>"},
		{`fn id<T>(x:T)->T{x}; id<i64?>(some(42))`,"Option<i64>"},
		{`alias F=fn(lazy [i64])->i64?; let f:F=fn(lazy x:[i64])->i64?{some(42)}; f([1/0])`,"Option<i64>"},
		{`struct Box<T>{value:T}; let x:Box<[i64]>=Box<[i64]>{value:[42]}; x.value`,"Array<i64>"},
		{`struct Node{children:[Node]}; Node{children:[]}`,"Node"},
	} {t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})}
	reject(t,`let x:{[i64]:i64}={}`,"HashMap key type must be hashable")
	reject(t,`let x:i64?=42`,"cannot assign")
	reject(t,`let x:Tensor<i64,2>=[1,2]`,"cannot assign")
	reject(t,`let x:Tensor<i64,1>=[1;2]`,"cannot assign")
	reject(t,`let x:[i64;]=[[1,2],[3,4]]`,"cannot assign")
	reject(t,`let x:[[i64]]=[1,2;3,4]`,"cannot assign")
}
