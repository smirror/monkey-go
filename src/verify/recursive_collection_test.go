package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

func TestRecursiveArrayLayouts(t *testing.T) {
	const tree = `struct Tree{n:u8,children:Array<Tree>};`
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`enum List{Nil,Cons(i64,Array<List>)}; fn f(xs:List)->Bool{xs==xs}`, verify.Verified},
		{`struct Tree{children:Array<Tree>}; fn f(xs:Tree)->Bool{xs==xs}`, verify.Verified},
		{tree + `type Wrapped Tree;fn f(x:Wrapped){x==x}`, verify.Verified},
		{tree + `fn f(x:Tree){x.children.len()==0}`, verify.Failed},
		{tree + `fn f(x:Tree){match x.children.first(){Option.None=>true,Option.Some(y)=>y.n<=255}}`, verify.Verified},
		{tree + `fn f(x:Tree){match x.children.first(){Option.None=>true,Option.Some(y)=>y.n<255}}`, verify.Failed},
		{tree + `fn f(xs:Array<Tree>){xs==xs}`, verify.Verified},
		{`struct A{bs:Array<B>};struct B{a:A};fn f(){let a=A{bs:[]};let b=B{a:a};A{bs:[b]}.bs.last()==some(b)}`, verify.Verified},
		{tree + `fn f(){let x=Tree{n:1,children:[]};let y=Tree{n:2,children:[x]};y.children.first()==some(x) && y!=x}`, verify.Verified},
		{`enum T{End(f64),More(Array<T>)};fn f(){T.More([T.End(-0.0)])==T.More([T.End(0.0)])}`, verify.Verified},
		{`enum T{End(i64),More(Array<T>)};fn f(){T.More([T.End(2)])==T.More([T.End(1)])}`, verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

func TestRecursiveMapLayouts(t *testing.T) {
	const tree = `struct Tree{n:u8,children:HashMap<Bool,Tree>};`
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{tree + `fn f(x:Tree){x.children.len()==0}`, verify.Failed},
		{tree + `fn f(x:Tree){match x.children.get(false){Option.None=>true,Option.Some(y)=>y.n<=255}}`, verify.Verified},
		{tree + `fn f(x:Tree){match x.children.get(true){Option.None=>true,Option.Some(y)=>y.n<255}}`, verify.Failed},
		{tree + `fn f(){let x=Tree{n:1,children:{}};let y=Tree{n:2,children:{true:x}};y.children.get(true)==some(x) && y.children.get(false)==none() && y!=x}`, verify.Verified},
		{`enum T{End,More(Array<Array<T>>)};fn f(){T.More([[T.End],[]])!=T.More([[],[T.End]])}`, verify.Verified},
		{`enum T{End,More(Array<HashMap<Bool,T>>)};fn f(){let t=T.More([{false:T.End}]);match t{T.More(xs)=>xs[0,false]==T.End,T.End=>false}}`, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

func TestRecursiveCollectionCutoff(t *testing.T) {
	const program = `struct Tree{children:Array<Tree>};
	fn walk(t:Tree)->Bool{match t.children.first(){Option.None=>true, Option.Some(c)=>walk(c)}};
	fn f(){let leaf=Tree{children:[]};walk(Tree{children:[leaf]})}`
	for depth, want := range map[int]verify.Status{1: verify.Failed, 2: verify.Verified} {
		q := build(t, program, verify.Options{Function: "f", Prove: true, MaxRecursionDepth: depth})
		checkQuery(t, q, want)
	}
}

func TestRecursiveCollectionUpdates(t *testing.T) {
	const program = `struct Tree<T>{value:T,children:Array<Tree<T>>};
	fn f(){let leaf=Tree<i64>{value:1,children:[]};let mut t=Tree<i64>{value:2,children:[leaf]};
	let old=t;t.children[0].value=3;
	old.children.first()==some(leaf) && t.children.first()!=some(leaf)}`
	q := build(t, program, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1})
	checkQuery(t, q, verify.Verified)
}
