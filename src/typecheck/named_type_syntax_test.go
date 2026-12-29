package typecheck_test

import "testing"

func TestNamedCollectionTypeIdentity(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let a:Array<i64>=[42]; let b:Tensor<i64,1>=a; b`, "Array<i64>"},
		{`let a:Tensor<i64,1>=[42]; let b:Array<i64>=a; b`, "Array<i64>"},
		{`let a:Tensor<i64,2>=[1;2]; let b:Matrix<i64>=a; b`, "Matrix<i64>"},
		{`let a:Tensor<i64,2>=[1;2]; a`, "Matrix<i64>"},
		{`fn id<T>(x:Tensor<T,1>)->Tensor<T,1>{x}; id([42])`, "Array<i64>"},
		{`fn id<T>(x:T)->T{x}; id<Tensor<i64,2>>([1;2])`, "Matrix<i64>"},
		{`let a:Matrix<i64>=[1,2;3,4]; let b:Tensor<i64,2>=a; b`, "Matrix<i64>"},
		{`fn id<T>(x:T)->T{x}; id<Matrix<i64>>([1;2])`, "Matrix<i64>"},
		{`let a:Matrix<i64>=[1;2]; a`, "Matrix<i64>"},
		{`let a:Array<Matrix<i64>>=[[1;2]]; a`, "Array<Matrix<i64>>"},
		{`let a:Option<Matrix<i64>>=some([1;2]); a`, "Option<Matrix<i64>>"},
		{`let a:HashMap<String,Array<Option<i64>>>={"a":[some(42)]}; a`, "HashMap<String,Array<Option<i64>>>"},
		{`let a:Tuple<i64,Bool>=(42,true); a`, "Tuple<i64,Bool>"},
		{`let a:Tuple<i64>=(42,); a`, "Tuple<i64>"},
		{`let a:Option<Option<i64>>=some(some(42)); a`, "Option<Option<i64>>"},
		{`fn id<T>(x:T)->T{x}; id<Array<i64>>([42])`, "Array<i64>"},
		{`fn id<T>(x:T)->T{x}; id<HashMap<String,i64>>({"a":42})`, "HashMap<String,i64>"},
		{`fn id<T>(x:T)->T{x}; id<Tuple<i64,Bool>>((42,true))`, "Tuple<i64,Bool>"},
		{`fn id<T>(x:T)->T{x}; id<Option<i64>>(some(42))`, "Option<i64>"},
		{`let f:fn(lazy Array<i64>)->Option<i64>=fn(lazy x:Array<i64>)->Option<i64>{some(42)}; f([1/0])`, "Option<i64>"},
		{`struct Box<T>{value:T}; let x:Box<Array<i64>>=Box<Array<i64>>{value:[42]}; x.value`, "Array<i64>"},
		{`struct Node{children:Array<Node>}; Node{children:[]}`, "Node"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	reject(t, `let x:HashMap<Array<i64>,i64>={}`, "HashMap key type must be hashable")
	reject(t, `let x:Option<i64>=42`, "cannot assign")
	reject(t, `let x:Tensor<i64,2>=[1,2]`, "cannot assign")
	reject(t, `let x:Tensor<i64,1>=[1;2]`, "cannot assign")
	reject(t, `let x:Matrix<i64>=[[1,2],[3,4]]`, "cannot assign")
	reject(t, `let x:Array<Array<i64>>=[1,2;3,4]`, "cannot assign")
}
