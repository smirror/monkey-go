package engine

import "testing"

func TestRecursiveNominalExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `enum List{Nil,Cons(i64,List)}; fn sum(xs:List)->i64{match xs{List.Nil=>0,List.Cons(n,rest)=>n+sum(rest)}}; let xs=List.Cons(20,List.Cons(22,List.Nil)); sum(xs)`, "42")
	executeTypedWant(t, s, `xs==List.Cons(20,List.Cons(22,List.Nil))`, "true")
	executeTypedWant(t, s, `match xs{List.Nil=>0,List.Cons(_,List.Nil)=>1,List.Cons(n,List.Cons(m,_))=>n+m}`, "42")
	executeTypedWant(t, s, `struct Tree{value:i64,children:Array<Tree>}; let leaf=Tree{value:1,children:[]}; let mut root=Tree{value:0,children:[leaf]}; let old=root; root.children[0].value=42; (root,old)`, "(Tree {value: 0, children: [Tree {value: 42, children: []}]}, Tree {value: 0, children: [Tree {value: 1, children: []}]})")
	executeTypedWant(t, s, `struct A{b:B}; struct B{a:Option<A>}; A{b:B{a:none()}}`, "A {b: B {a: None}}")
	executeTypedWant(t, s, `struct Node{next:Option<Node>}; let mut root=Node{next:none()}; let old=root; root.next=some(Node{next:none()}); root.next.isSome() && !old.next.isSome()`, "true")
	typedFailureWant(t, s, `struct Bad{next:Bad}`, "cannot construct a finite value")
	executeTypedWant(t, s, `struct Bad{value:i64}; Bad{value:42}`, "Bad {value: 42}")
}
func TestRecursiveNominalModule(t *testing.T) {
	files := memoryModules{
		"list.mk": `enum List{Nil,Cons(i64,List)}; fn make()->List{List.Cons(42,List.Nil)}; {"List":List,"make":make}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import list as lib; match lib.make(){lib.List.Nil=>0,lib.List.Cons(n,_)=>n}`, "42")
}
