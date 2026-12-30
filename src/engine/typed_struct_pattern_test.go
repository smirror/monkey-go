package engine

import "testing"

func TestTypedStructPatterns(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct Point {x:i64,y:i64};let p=Point{x:20,y:22};let Point{x,y}=p;x+y", "42")
	executeTypedWant(t, s, "match p { Point{y:22,x:v}=>v, Point{x}=>x+1 }", "20")
	executeTypedWant(t, s, "struct Box<T>{value:T};let b=Box<i64>{value:42};let Box<i64>{value:n}=b;n", "42")
	executeTypedWant(t, s, "struct Flag {b:Bool};let f=Flag{b:true};match f {Flag{b:true}=>1,Flag{b:false}=>2}", "1")
	executeTypedWant(t, s, "let mut Point{x:q}=p;q=1;q", "1")
	typedFailureWant(t, s, "match p {Point{x:0}=>1}", "non-exhaustive")
	typedFailureWant(t, s, "let Point{z}=p", "unknown or duplicate")
	typedFailureWant(t, s, "let Point{x:0}=p", "refutable")
	typedFailureWant(t, s, "let Point{x:a,y:a}=p", "duplicate")
}
