package verify_test

import (
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestRecursiveStorageInputs(t *testing.T) {
	for _, source := range []string{
		`struct Tree{children:HashMap<Bool,Tree>|HashMap<String,Tree>};fn f(x:Tree){x==x}`,
		`struct Tree{children:Matrix<Tree>|Matrix<i64>};fn f(x:Tree){x==x}`,
		`struct Tree{children:Tensor<Tree>|Tensor<i64>};fn f(x:Tree){x==x}`,
		`struct Tree{children:Array<Tree>|Array<i64>};fn f(x:Tree){x==x}`,
		`struct Tree{children:Matrix<Tree>}; fn f(t:Tree){t==t}`,
		`struct Tree{children:Tensor<Tree>}; fn f(t:Tree){t==t}`,
		`struct Tree{children:HashMap<String,Tree>}; fn f(t:Tree){t==t}`,
		`struct Tree{children:HashMap<i64,Tree>}; fn f(t:Tree){t==t}`,
		`struct Tree{children:HashMap<String,Tree>};type Wrapped Tree;fn f(x:Wrapped){x==x}`,
		`enum List{Nil,Cons(i64,HashMap<i64,List>)}; fn f(xs:List)->Bool{xs==xs}`,
		`struct Tree{children:Array<HashMap<String,Tree>>}; fn f(xs:Tree)->Bool{xs==xs}`,
		`struct Tree{children:Tensor<Tree,3>}; fn f(t:Tree){t.children.rank()==3}`,
		`enum T{End,Node(Tensor<T,0>)};fn f(x:Tensor<T,0>){x.size()==1}`,
	} {
		t.Run(source, func(t *testing.T) {
			q := build(t, source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, verify.Verified)
		})
	}
}

const (
	matrix = `struct Tree{children:Matrix<Tree>};`
	tensor = `struct Tree{children:Tensor<Tree>};`
	ints   = `struct Tree{n:u8,children:HashMap<i64,Tree>};`
	texts  = `struct Tree{children:HashMap<String,Tree>};`
)

var recursiveStorageCases = []struct {
	name, source, replay string
	want                 verify.Status
}{
	{"union symbolic child", `struct Tree{children:Array<Tree>|Array<i64>};fn f(x:Tree){
		Tree{children:[x]}==Tree{children:[1]}
	}`, `f(Tree{children:[1]})`, verify.Failed},
	{"union last byte in range", `struct Tree{children:Array<Tree>|Array<u8>};fn f(x:Tree){
		let y:Array<u8>=[0,255];x!=Tree{children:y}
	}`, `let y:Array<u8>=[0,255];f(Tree{children:y})`, verify.Failed},
	{"union last byte overflow", `struct Tree{children:Array<Tree>|Array<u8>};fn f(x:Tree){
		x.children!=[0,256]
	}`, `let y:Array<u8>=[0,255];f(Tree{children:y})`, verify.Verified},
	{"union symbolic key", `struct Tree{children:HashMap<Bool,Option<Tree>>|HashMap<Bool,Option<i64>>};fn f(k:Bool){
		let x:HashMap<Bool,Option<Tree>>={k:none()};let y:HashMap<Bool,Option<i64>>={k:none()};Tree{children:x}==Tree{children:y}
	}`, `f(false) && f(true)`, verify.Verified},
	{"cross-width hit", ints + `fn f(){
		let leaf=Tree{n:0,children:{}};let a=Tree{n:1,children:{255:leaf}};
		let b:HashMap<u8,Tree>={255:leaf};a.children==b && b==a.children
	}`, `f()`, verify.Verified},
	{"cross-width absence", ints + `fn f(){
		let leaf=Tree{n:0,children:{}};let a=Tree{n:1,children:{256:leaf}};
		let b:HashMap<u8,Tree>={0:leaf};a.children==b
	}`, `f()`, verify.Failed},
	{"integer projections", ints + `fn f(){
		let leaf=Tree{n:0,children:{}};let other=Tree{n:1,children:{}};
		let m=Tree{n:2,children:{10:leaf,-2:leaf,10:other}}.children;
		m.len()==2 && m.keys()==[-2,10] && m.entries()==[(-2,leaf),(10,other)] && m.values()==[leaf,other]
	}`, `f()`, verify.Verified},
	{"byte order not insertion order", texts + `fn f(){
		let leaf=Tree{children:{}};let m=Tree{children:{"é":leaf,"a":leaf}}.children;
		m.keys()==["é","a"]
	}`, `f()`, verify.Failed},
	{"nested absence is a value", `struct Node{edges:HashMap<i64,Option<Node>>};fn f(){
		let n=Node{edges:{0:none()}}; n.edges.values().first()==some(none()) && n.edges.remove(0).len()==0
	}`, `f()`, verify.Verified},
	{"matrix zero axis", matrix + `fn f(x:Tree){
			let m=x.children; m.shape().get(0)!=some(0) || m.size()==0
		}`, `let a:Array<Tree>=[];match a.reshape([0,3]){Result.Ok(m)=>f(Tree{children:m}),Result.Err(_)=>false}`, verify.Verified},
	{"matrix nonempty", matrix + `fn f(x:Tree){x.children.size()==0}`,
		`let a:Array<Tree>=[];match a.reshape([0,3]){
				Result.Ok(m)=>f(Tree{children:[Tree{children:m};]}),Result.Err(_)=>true
			}`, verify.Failed},
	{"tensor nonempty", tensor + `fn f(x:Tree){x.children.size()==0}`,
		`let a:Array<Tree>=[];let leaf=Tree{children:a};f(Tree{children:[leaf]})`, verify.Failed},
	{"matrix shape and signed zero", `enum T{End(f64),Node(Matrix<T>)};fn f(){
			let x=T.End(0.0);let y=T.Node([x,x;]);
			y==T.Node([T.End(-0.0),x;]) && y!=T.Node([x;x])
		}`, `f()`, verify.Verified},
	{"tensor contents", `enum T{End(i64),Node(Tensor<T>)};fn f(){
			let x=T.End(1);let t:Tensor<T>=[x,x;];let y=T.Node(t);
			match y{T.Node(a)=>a.get([-1,0])==some(T.End(2)),T.End(_)=>false}
		}`, `f()`, verify.Failed},
	{"integer membership", ints + `fn f(x:Tree){!x.children.contains(-7)}`,
		`let a=Tree{n:255,children:{}};f(Tree{n:0,children:{-7:a}})`, verify.Failed},
	{"string membership", texts + `fn f(x:Tree,k:String){!x.children.contains(k)}`,
		`let a=Tree{children:{}};f(Tree{children:{"猿":a}},"猿")`, verify.Failed},
	{"integer snapshots", ints + `fn f(){
			let a=Tree{n:1,children:{}};let mut b=Tree{n:2,children:{-4:a}};let old=b;
			b.children[-4].n=3;b.children[0]=a;
			old.children[-4]==a && b.children[-4]!=a && b.children.remove(-4)=={0:a}
		}`, `f()`, verify.Verified},
	{"string ordering", texts + `fn f(){
			let a=Tree{children:{}};let b=Tree{children:{"":a}};
			let x=Tree{children:{"xy":b,"x":a,"":b,"猿":a}};
			let y=Tree{children:{"":b,"猿":a,"x":a,"xy":b}};
			x==y && x.children.get("x")==some(a) && x.children.remove("xy").get("xy")==none()
		}`, `f()`, verify.Verified},
	{"duplicate last wins", ints + `fn f(k:i64){
			let a=Tree{n:1,children:{}};let b=Tree{n:2,children:{k:a}};
			let c=Tree{n:3,children:{k:a,k:b}};c.children.get(k)==some(b)
		}`, `f(3)`, verify.Verified},
	{"merge overwrite", ints + `fn f(k:i64){
			let a=Tree{n:1,children:{}};let b=Tree{n:2,children:{k:a}};
			let c=b.children.merge({k:b});c.get(k)==some(a)
		}`, `f(3)`, verify.Failed},
	{"nested map", `enum T{End(f64),Node(Array<HashMap<String,T>>)};fn f(){
			let x=T.Node([{"a":T.End(-0.0)}]);x==T.Node([{"a":T.End(0.0)}])
		}`, `f()`, verify.Verified},
	{"stored none", `struct Tree{children:HashMap<u8,Option<Tree>>};fn f(){
			let a=Tree{children:{255:none()}};a.children.get(255)==some(none()) && !a.children.contains(0)
		}`, `f()`, verify.Verified},
}

func TestRecursiveStorageParity(t *testing.T) {
	for _, tc := range recursiveStorageCases {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1})
			checkLookupReplay(t, tc.source+"; "+tc.replay, tc.want)
			t.Run("Z3", func(t *testing.T) { checkQuery(t, q, tc.want) })
		})
	}
}

func TestRecursiveMapComparisonInputs(t *testing.T) {
	q := build(t, `struct Tree{children:HashMap<i64,Tree>};fn f(x:Tree,y:HashMap<u8,Tree>){x.children==y}`, verify.Options{Function: "f", Prove: true})
	if !strings.Contains(q.Script(), "(forall ") || !strings.Contains(q.Script(), "(select p1 ") {
		t.Fatal("map equality must cover the entire key domain")
	}
}

func TestRecursiveViewInputs(t *testing.T) {
	q := build(t, texts+`fn f(x:Tree){x.children.keys()}`, verify.Options{Function: "f"})
	if !strings.Contains(q.Script(), "define-fun-rec view") {
		t.Fatal("missing complete list projection")
	}
}

// Probe the physical input domain directly: no source constructor can make
// a duplicate slot, an absent entry or an out-of-range u8. With a false
// claim a valid representation must still give SAT, not a vacuous proof.
func TestRecursiveMapStorageDomain(t *testing.T) {
	const source = `struct Tree{n:u8,children:HashMap<u8,Tree>}; fn f(x:Tree){false}`
	// This declaration group is Option<Tree> (d0), map (storage1), Tree (d2).
	const leaf = `(d0c1 (d2c0 255 storage1c0))`
	const last = `(storage1c1 255 ` + leaf + ` storage1c0)`
	for _, tc := range []struct {
		name, entries string
		want          verify.Status
	}{
		{"both endpoints", `(storage1c1 0 ` + leaf + ` ` + last + `)`, verify.Failed},
		{"duplicate", `(storage1c1 255 ` + leaf + ` ` + last + `)`, verify.Verified},
		{"key overflow", `(storage1c1 256 ` + leaf + ` storage1c0)`, verify.Verified},
		{"child overflow", `(storage1c1 0 (d0c1 (d2c0 256 storage1c0)) storage1c0)`, verify.Verified},
		{"absent slot", `(storage1c1 0 d0c0 storage1c0)`, verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, source, verify.Options{Function: "f", Prove: true})
			q.SMTLIB += "(assert (= p0 (d2c0 0 " + tc.entries + ")))\n"
			checkQuery(t, q, tc.want)
		})
	}
}
