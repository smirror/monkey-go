package engine

import "testing"

func TestNamedTypeExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let a:HashMap<String,Array<Option<i64>>>={"a":[some(42)]}; let b:HashMap<String,Array<Option<i64>>>=a; a==b`, "true")
	executeTypedWant(t, s, `let point:Tuple<i64,i64>=(20,22); let (x,y):Tuple<i64,i64>=point; x+y`, "42")
	executeTypedWant(t, s, `fn inc(x:Option<i64>)->Option<i64>{some(x?+1)}; inc(some(41))`, "Some(42)")
	executeTypedWant(t, s, `inc(none())`, "None")
	executeTypedWant(t, s, `fn id<T>(x:T)->T{x}; id<Array<i64>>([42])`, "[42]")
	executeTypedWant(t, s, `id<Option<i64>>(some(42))`, "Some(42)")
	executeTypedWant(t, s, `let f:fn(lazy Array<i64>)->i64=fn(lazy x:Array<i64>)->i64{42}; f([1/0])`, "42")
	executeTypedWant(t, s, `struct Box<T>{value:T}; let b:Box<Array<i64>>=Box<Array<i64>>{value:[42]}; let Box<Array<i64>>{value}=b; value`, "[42]")
	executeTypedWant(t, s, `let n:Option<Option<i64>>=some(none()); n`, "Some(None)")
}

func TestNamedTypeModuleIdentity(t *testing.T) {
	files := memoryModules{"lib.mk": `type Values Array<Option<i64>>; fn make()->Values{Values([some(42)])}; {"Values":Values,"make":make}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `let lib=import("lib.mk"); let b:lib.Values=lib.make(); let a:Array<Option<i64>>=underlying(b); lib.Values(a)==b`, "true")
}

func TestNamedMatrixExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let mut m:Matrix<i64>=[1,2;3,4]; let original:Matrix<i64>=m; m[0,1]=42; (original,m)`, "([1, 2; 3, 4], [1, 42; 3, 4])")
	executeTypedWant(t, s, `fn id<T>(x:T)->T{x}; id<Matrix<i64>>([1;2])`, "[1; 2]")
	executeTypedWant(t, s, `let g:Matrix<i64>=[42;]; g.get(0,0)`, "Some(42)")
	executeTypedWant(t, s, `let a:Option<Matrix<i64>>=some([1;2]); a`, "Some([1; 2])")
}

func TestFixedSequenceRankAliases(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let mut a:Tensor<i64,1>=[1,2]; let before:Array<i64>=a; a[0]=42; (before,a)`, "([1, 2], [42, 2])")
	executeTypedWant(t, s, `let m:Tensor<i64,2>=[1,2;3,4]; let b:Matrix<i64>=m; b.get(1,1)`, "Some(4)")
	executeTypedWant(t, s, `fn id<T>(x:T)->T{x}; id<Tensor<i64,2>>([1;2])`, "[1; 2]")
}

func TestSequenceRankAndSize(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `let a=[1,2,3]; let m=[1,2;3,4]; match m.reshape(m.shape()){Ok(t)=>(a.rank(),a.size(),m.rank(),m.size(),t.rank(),t.size()),Err(_)=>(-1,-1,-1,-1,-1,-1)}`, "(1, 3, 2, 4, 2, 4)")
		executeTypedWant(t, s, `let emptyShape=[0,3]; let dims=[0].rest(); match [42;].reshape(dims){Ok(scalar)=>match [1;].broadcastTo(emptyShape){Ok(empty)=>([1,2].push(3).size(),[[1],[2,3]].size(),scalar.rank(),scalar.size(),empty.size()),Err(_)=>(-1,-1,-1,-1,-1)},Err(_)=>(-1,-1,-1,-1,-1)}`, "(3, 2, 0, 1, 0)")
	}
}
