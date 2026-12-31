package engine

import "testing"

func TestForInProductPatterns(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut total=0; for (key,value) in {2:20,1:22}.entries(){ total+=value }; total", "42")
	executeTypedWant(t, s, "let mut total=0; for ((a,b),_) in [((20,22),true)]{total+=a+b}; total", "42")
	executeTypedWant(t, s, "struct P{x:i64,y:i64}; let points=[P{x:20,y:22}]; let mut total=0; for mut P{x,y} in points{x+=1;total+=x+y}; (total,points.get(0).unwrapOr(P{x:0,y:0}).x)", "(43, 20)")
	executeTypedWant(t, s, "let mut f=fn(){0}; let mut g=fn(){0}; for (a,b) in [(1,2),(3,4)]{if a==1{f=fn(){a+b}}else{g=fn(){a+b}}}; (f(),g())", "(3, 7)")
	executeTypedWant(t, s, "let mut calls=0; fn items(){calls+=1;[(1,2),(3,4)]};let mut total=0; outer:for (a,b) in items(){for i in [0]{if a==1{continue outer};total+=a+b;break outer}}; (total,calls)", "(7, 1)")
	executeTypedWant(t, s, "let a=42; for (a,b) in [(1,2)]{a+b}; a", "42")
	executeTypedWant(t, s, "let mut total=0; for (x,_) in [(42,true)].iter(){total+=x}; total", "42")
	typedFailureWant(t, s, "for (x,y) in [1,2]{}", "tuple destructuring")
	typedFailureWant(t, s, "for (x,y,z) in [(1,2)]{}", "tuple destructuring")
	typedFailureWant(t, s, "for P{z} in points{}", "unknown or duplicate")
	typedFailureWant(t, s, "for P{x} in [(1,2)]{}", "struct destructuring")
	typedFailureWant(t, s, "for (x,y) in [(1,2)]{x=3}", "immutable")
	typedFailureWant(t, s, "for (outside,unused) in [(1,2)]{}; outside", "identifier not found")
}
