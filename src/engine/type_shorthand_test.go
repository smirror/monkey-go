package engine

import "testing"

func TestTypeShorthandExecution(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`alias Groups={String:[i64?]}; let a:Groups={"a":[some(42)]}; let b:HashMap<String,Array<Option<i64>>>=a; a==b`,"true")
	executeTypedWant(t,s,`let point:(i64,i64)=(20,22); let (x,y):(i64,i64)=point; x+y`,"42")
	executeTypedWant(t,s,`fn inc(x:i64?)->i64?{some(x?+1)}; inc(some(41))`,"Some(42)")
	executeTypedWant(t,s,`inc(none())`,"None")
	executeTypedWant(t,s,`fn id<T>(x:T)->T{x}; id<[i64]>([42])`,"[42]")
	executeTypedWant(t,s,`id<i64?>(some(42))`,"Some(42)")
	executeTypedWant(t,s,`alias Lazy=fn(lazy [i64])->i64; let f:Lazy=fn(lazy x:[i64])->i64{42}; f([1/0])`,"42")
	executeTypedWant(t,s,`struct Box<T>{value:T}; let b:Box<[i64]>=Box<[i64]>{value:[42]}; let Box<[i64]>{value}=b; value`,"[42]")
	executeTypedWant(t,s,`let n:i64??=some(none()); n`,"Some(None)")
}

func TestTypeShorthandModuleIdentity(t *testing.T) {
	files:=memoryModules{"lib.mk":`alias Values=[i64?]; fn make()->Values{[some(42)]}; {"Values":Values,"make":make}`}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk"); let a:[i64?]=lib.make(); let b:lib.Values=a; a==b`,"true")
}

func TestMatrixTypeShorthandExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let mut m:[i64;]=[1,2;3,4]; let original:Matrix<i64>=m; m[0,1]=42; (original,m)`, "([1, 2; 3, 4], [1, 42; 3, 4])")
	executeTypedWant(t, s, `fn id<T>(x:T)->T{x}; id<[i64;]>([1;2])`, "[1; 2]")
	executeTypedWant(t, s, `alias Grid<T>=[T;]; let g:Grid<i64>=[42;]; g.get(0,0)`, "Some(42)")
	executeTypedWant(t, s, `let a:[i64;]?=some([1;2]); a`, "Some([1; 2])")
}

func TestFixedSequenceRankAliases(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let mut a:Tensor<i64,1>=[1,2]; let before:[i64]=a; a[0]=42; (before,a)`, "([1, 2], [42, 2])")
	executeTypedWant(t, s, `alias Grid<T>=Tensor<T,2>; let m:Grid<i64>=[1,2;3,4]; let b:[i64;]=m; b.get(1,1)`, "Some(4)")
	executeTypedWant(t, s, `fn id<T>(x:T)->T{x}; id<Tensor<i64,2>>([1;2])`, "[1; 2]")
}

func TestSequenceRankAndSize(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t,s,`let a=[1,2,3]; let m=[1,2;3,4]; match m.reshape(m.shape()){Ok(t)=>(a.rank(),a.size(),m.rank(),m.size(),t.rank(),t.size()),Err(_)=>(-1,-1,-1,-1,-1,-1)}`, "(1, 3, 2, 4, 2, 4)")
		executeTypedWant(t,s,`let emptyShape=[0,3]; let dims=[0].rest(); match [42;].reshape(dims){Ok(scalar)=>match [1;].broadcastTo(emptyShape){Ok(empty)=>([1,2].push(3).size(),[[1],[2,3]].size(),scalar.rank(),scalar.size(),empty.size()),Err(_)=>(-1,-1,-1,-1,-1)},Err(_)=>(-1,-1,-1,-1,-1)}`, "(3, 2, 0, 1, 0)")
	}
}
