package engine

import "testing"

func TestTypedRecordExecutionAndIdentity(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"struct P{x:f64,y:i64};","()")
	executeTypedWant(t,s,"let p=new P{y:2,x:42}; p","P {x: 42.0, y: 2}")
	executeTypedWant(t,s,"p.x","42.0")
	executeTypedWant(t,s,"type Alias=P; p==new Alias{x:42,y:2}","true")
	executeTypedWant(t,s,"struct Q{x:f64,y:i64}; p==new Q{x:42,y:2}","false")
	executeTypedWant(t,s,"type(p)","RECORD")
	typedFailureWant(t,s,"let q:Q=p;","cannot assign P to Q")
	executeTypedWant(t,s,"p.y","2")
}

func TestRecordInitializersRunInSourceOrder(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"struct P{x:i64,y:i64}; let mut n=0; new P{y:n+=1,x:n+=1}","P {x: 2, y: 1}")
	executeTypedWant(t,s,"n","2")
	executeTypedWant(t,s,"let f=fn()->i64{new P{x:if (true){return 42;} else {0},y:0}; 0}; f()","42")
	executeTypedWant(t,s,"let m=macro(x){new P{x:x,y:1}}; m(42).x","42")
}

func TestTypedRecordTypeCommitBoundary(t *testing.T){
	s:=NewSession(Options{Typed:true})
	typedFailureWant(t,s,"struct Bad{x:Missing}","unknown or unsupported type")
	typedFailureWant(t,s,"new Bad{}","unknown or unsupported type")
	typedFailureWant(t,s,"1/0; struct Later{x:i64}","division by zero")
	executeTypedWant(t,s,"new Later{x:42}.x","42")
}
