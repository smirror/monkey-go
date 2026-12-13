package typecheck_test

import (
	"monkey-go/src/semantic"
	"testing"
)

func TestCheckedAssociatedArgumentFrames(t *testing.T){
	assertReceiverArgumentFrame(t,`struct P{x:i64};impl P { f(lazy x:i64)->i64{x} };let mut n=0;P.f(n+=1)`,semantic.ByName)
	assertReceiverArgumentFrame(t,`struct P{x:i64};impl P { f(x:i64)->i64{x} };let mut n=0;P.f(n+=1)`,semantic.Eager)
	assertReceiverArgumentFrame(t,`struct P{x:i64};impl P { f(lazy x:i64)->i64{x} };alias Q=P;let mut n=0;Q.f(n+=1)`,semantic.ByName)
}
