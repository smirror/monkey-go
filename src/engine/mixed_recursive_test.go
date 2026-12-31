package engine

import "testing"

func TestMixedRecursiveNominalSnapshots(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Root{children:Array<Branch<i64>>};struct Branch<T>{value:T,parent:Option<Root>};let mut root=Root{children:[Branch{value:1,parent:none()}]};let snapshot=root;root.children[0].value=42;(root.children.get(0).unwrapOr(Branch{value:0,parent:none()}).value,snapshot.children.get(0).unwrapOr(Branch{value:0,parent:none()}).value)`, "(42, 1)")
	executeTypedWant(t, s, `root==snapshot`, "false")
	executeTypedWant(t, s, `method<T> Branch<T>.get(self)->T{self.value};root.children.get(0).unwrapOr(Branch{value:0,parent:none()}).get()`, "42")
}
func TestMixedRecursiveEnumCoverage(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `enum Root{End,Next(Branch<i64>)};enum Branch<T>{End(T),Back(Root)};fn sum(r:Root)->i64{match r{Root.End=>0,Root.Next(Branch<i64>.End(n))=>n,Root.Next(Branch<i64>.Back(r))=>sum(r)}};sum(Root.Next(Branch.Back(Root.Next(Branch.End(42)))))`, "42")
	typedFailureWant(t, s, `fn bad(r:Root){match r{Root.End=>0,Root.Next(Branch<i64>.End(n))=>n}}`, "non-exhaustive match")
}
func TestMixedRecursiveModuleIdentity(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{
		"mixed.mk": `struct Root{child:Branch<i64>};struct Branch<T>{value:T,parent:Option<Root>};fn make()->Root{Root{child:Branch{value:42,parent:none()}}};{"Root":Root,"Branch":Branch,"make":make}`,
	}}})
	executeTypedWant(t, s, `import mixed as lib;let root:lib.Root=lib.make();let b:lib.Branch<i64>=root.child;b.value`, "42")
	executeTypedWant(t, s, `import "./mixed.mk" as again;lib.make()==again.make()`, "true")
}
func TestMixedRecursiveFailedGroupDoesNotPublish(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, `struct Root{child:Branch<i64>};struct Branch<T>{parent:Root}`, "cannot construct a finite value")
	executeTypedWant(t, s, `struct Root{child:Branch<i64>};struct Branch<T>{value:T,parent:Option<Root>};Root{child:Branch{value:42,parent:none()}}.child.value`, "42")
}
func TestMixedRecursiveFiniteValue(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Root{next:Option<Branch<i64>>};struct Branch<T>{value:T,parent:Root};let root=Root{next:none()};let b=Branch{value:42,parent:root};let updated=Root{next:some(b)};match updated.next{Some(n)=>n.parent==root && n.value==42,None=>false}`, "true")
}
