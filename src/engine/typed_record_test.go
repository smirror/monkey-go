package engine

import "testing"

func TestTypedRecordExecutionAndIdentity(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:f64,y:i64};", "()")
	executeTypedWant(t, s, "let p=P{y:2,x:42}; p", "P {x: 42.0, y: 2}")
	executeTypedWant(t, s, "p.x", "42.0")
	executeTypedWant(t, s, "p==P{x:42,y:2}", "true")
	executeTypedWant(t, s, "struct Q{x:f64,y:i64}; p==Q{x:42,y:2}", "false")
	executeTypedWant(t, s, "type(p)", "RECORD")
	typedFailureWant(t, s, "let q:Q=p;", "cannot assign P to Q")
	executeTypedWant(t, s, "p.y", "2")
}

func TestRecordInitializersRunInSourceOrder(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64,y:i64}; let mut n=0; P{y:n+=1,x:n+=1}", "P {x: 2, y: 1}")
	executeTypedWant(t, s, "n", "2")
	executeTypedWant(t, s, "let f=fn()->i64{P{x:if (true){return 42;} else {0},y:0}; 0}; f()", "42")
	executeTypedWant(t, s, "let m=macro(x){P{x:x,y:1}}; m(42).x", "42")
}

func TestTypedRecordTypeCommitBoundary(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, "struct Bad{x:Missing}", "unknown or unsupported type")
	typedFailureWant(t, s, "Bad{}", "unknown or unsupported type")
	typedFailureWant(t, s, "1/0; struct Later{x:i64}", "division by zero")
	executeTypedWant(t, s, "Later{x:42}.x", "42")
}

func TestFieldUpdateValueSemantics(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64,y:f64}; struct Box{p:P,items:Array<P>,matrix:Matrix<P>,h:HashMap<String,P>,value:i64}; let p=P{x:1,y:2}; let original=Box{p:p,items:[p],matrix:[p;],h:{\"p\":p},value:1}; let mut b=original; b.p.x+=41", "42")
	executeTypedWant(t, s, "b.p.y=7", "7.0")
	executeTypedWant(t, s, "b.items[0].x=11", "11")
	executeTypedWant(t, s, "b.matrix[0,0].x=12", "12")
	executeTypedWant(t, s, "b.h[\"p\"].x=13", "13")
	executeTypedWant(t, s, "b.h[\"new\"]=P{x:14,y:2}", "P {x: 14, y: 2.0}")
	executeTypedWant(t, s, "(b.p,b.items[0],b.matrix[0,0],b.h[\"p\"],b.h[\"new\"])", "(P {x: 42, y: 7.0}, P {x: 11, y: 2.0}, P {x: 12, y: 2.0}, P {x: 13, y: 2.0}, P {x: 14, y: 2.0})")
	executeTypedWant(t, s, "(original.p,original.items[0],original.matrix[0,0],original.h[\"p\"],original.h[\"new\"])", "(P {x: 1, y: 2.0}, P {x: 1, y: 2.0}, P {x: 1, y: 2.0}, P {x: 1, y: 2.0}, None)")
	executeTypedWant(t, s, "b.value=99; (original.value,b.value)", "(1, 99)")
	executeTypedWant(t, s, "p.x", "1")
}

func TestMixedUpdateCaptureAndFailure(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; struct B{items:Array<P>,h:HashMap<String,P>}; let mut b=B{items:[P{x:1}],h:{}}; let mut n=0; let index=fn()->i64{n=n*10+1;0}; let rhs=fn()->i64{n=n*10+2;42}; b.items[index()].x=rhs()", "42")
	executeTypedWant(t, s, "n", "12")
	executeTypedWant(t, s, "b.items[0]", "P {x: 42}")
	typedFailureWant(t, s, "b.items[8].x=rhs()", "array update index out of range")
	typedFailureWant(t, s, "b.h[\"missing\"].x=rhs()", "missing HashMap key in update path")
	typedFailureWant(t, s, "b.items[0].x/=0", "division by zero")
	executeTypedWant(t, s, "n", "12")
	executeTypedWant(t, s, "b.items[0]", "P {x: 42}")
	executeTypedWant(t, s, "b.h", "{}")
	executeTypedWant(t, s, "let f=fn(x:Option<i64>)->Option<i64>{b.items[0].x=x?;some(1)}; f(none())", "None")
	executeTypedWant(t, s, "b.items[0]", "P {x: 42}")
	executeTypedWant(t, s, "f(some(43))", "Some(1)")
	executeTypedWant(t, s, "b.items[0]", "P {x: 43}")
}

func TestFieldUpdateSnapshotAndMacros(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64,y:i64}; let mut p=P{x:1,y:2}; let before=p; p.x=if (true){p=P{x:9,y:9};42}else{0}; p", "P {x: 42, y: 2}")
	executeTypedWant(t, s, "before", "P {x: 1, y: 2}")
	executeTypedWant(t, s, "let field=macro(v){v.x}; field(p)+=1; p.x", "43")
	executeTypedWant(t, s, "let f=fn(mut x:P)->P{x.y=99;x}; f(p)", "P {x: 43, y: 99}")
	executeTypedWant(t, s, "p", "P {x: 43, y: 2}")
}
