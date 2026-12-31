package engine

import "testing"

func TestRecursiveGenericValues(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `enum List<T>{Nil,Cons(T,List<T>)}; fn length<T>(xs:List<T>)->i64{match xs{List<T>.Nil=>0,List<T>.Cons(_,tail)=>1+length(tail)}}; let a=List.Cons(20,List.Cons(22,List<i64>.Nil)); length(a)`, "2")
	executeTypedWant(t, s, `let b=List.Cons("a",List<String>.Nil); (length(b),a==List.Cons(20,List.Cons(22,List<i64>.Nil)),List<String>.Nil==List<i64>.Nil)`, "(1, true, false)")
	executeTypedWant(t, s, `method<T> List<T>.length(self)->i64{match self{List<T>.Nil=>0,List<T>.Cons(_,tail)=>1+tail.length()}}; (a.length(),b.length())`, "(2, 1)")
	executeTypedWant(t, s, `match a{List<i64>.Nil=>0,List<i64>.Cons(_,List<i64>.Nil)=>1,List<i64>.Cons(x,List<i64>.Cons(y,_))=>x+y}`, "42")
	executeTypedWant(t, s, `struct Tree<T>{value:T,children:Array<Tree<T>>}; let mut root=Tree{value:1,children:[Tree{value:2,children:[]}]}; let snapshot=root; root.children[0].value=42; (root.children.get(0).unwrapOr(root).value,snapshot.children.get(0).unwrapOr(snapshot).value)`, "(42, 2)")
	executeTypedWant(t, s, `struct A<T>{b:B<T>}; struct B<U>{a:Option<A<U>>}; let a=A<i64>{b:B{a:none()}}; a.b.a.isSome()`, "false")
	typedFailureWant(t, s, `struct Bad<T>{next:Option<Bad<Array<T>>>}`, "growing type argument cycle")
	executeTypedWant(t, s, `struct Bad<T>{value:T}; Bad{value:42}.value`, "42")
}
func TestRecursiveGenericModule(t *testing.T) {
	files := memoryModules{"list.mk": `enum List<T>{Nil,Cons(T,List<T>)}; fn one<T>(x:T)->List<T>{List<T>.Cons(x,List<T>.Nil)}; {"List":List,"one":one}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import list as lib; match lib.one(42){lib.List<i64>.Nil=>0,lib.List<i64>.Cons(x,_)=>x}`, "42")
}
