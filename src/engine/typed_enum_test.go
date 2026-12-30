package engine

import (
	"monkey-go/src/object"
	"testing"
)

func TestTypedEnumIdentityAndValueSemantics(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "enum Event{Idle,Move(i64,f64),Text(String)};", "()")
	executeTypedWant(t, s, "let event=Event.Move(42,2); event", "Event.Move(42, 2.0)")
	executeTypedWant(t, s, "type(event)", "ENUM")
	executeTypedWant(t, s, "match event{Event.Idle=>0,Event.Move(x,y)=>x,Event.Text(s)=>s.len()}", "42")
	executeTypedWant(t, s, "Event.Move(42,2)==event", "true")
	executeTypedWant(t, s, "enum Other{Move(i64,f64)}; Other.Move(42,2)==event", "false")
	executeTypedWant(t, s, "Event.Idle==Event.Idle", "true")
	executeTypedWant(t, s, "Event.Idle!=Event.Text(\"hi\")", "true")
	executeTypedWant(t, s, "let mut copy=event; copy=Event.Idle; (copy,event)", "(Event.Idle, Event.Move(42, 2.0))")
	executeTypedWant(t, s, "enum Box{Value(Array<i64>),Empty}; let a=[1]; let boxed=Box.Value(a); let updated=match boxed{Box.Value(v)=>v.push(42),Box.Empty=>[0]}; updated.get(1).unwrapOr(0)", "42")
	executeTypedWant(t, s, "Box.Value(a)==boxed", "true")
	executeTypedWant(t, s, "Box.Value([42])==boxed", "false")
}

func TestEnumEvaluationOrderAndCheckedPropagation(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "enum E{Idle,Pair(i64,i64)}; let mut n=0; let next=fn()->i64{n+=1;n}; E.Pair(next(),next())", "E.Pair(1, 2)")
	executeTypedWant(t, s, "n", "2")
	executeTypedWant(t, s, "let f=fn(x:Option<i64>)->Option<E>{some(E.Pair(x?,next()))}; f(none())", "None")
	executeTypedWant(t, s, "n", "2")
	executeTypedWant(t, s, "f(some(42))", "Some(E.Pair(42, 3))")
	executeTypedWant(t, s, "match some(E.Pair(1,2)){None=>0,Some(E.Idle)=>0,Some(E.Pair(a,b))=>a+b}", "3")
	executeTypedWant(t, s, "let make=macro(x){E.Pair(x,x)}; make(7)", "E.Pair(7, 7)")
	executeTypedWant(t, s, "let read=macro(x){match x{E.Idle=>0,E.Pair(a,b)=>a+b}}; read(make(21))", "42")
}

func TestEnumDeclarationCommitAndUncheckedRejection(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, "enum Bad{A(Missing)}", "unknown or unsupported type")
	typedFailureWant(t, s, "Bad.A(1)", "identifier not found: Bad")
	typedFailureWant(t, s, "1/0; enum Later{A}", "division by zero")
	value := executeTypedWant(t, s, "Later.A", "Later.A").Value
	if _, ok := value.(*object.Enum); !ok {
		t.Fatal("enum runtime representation missing")
	}
	typedFailureWant(t, NewSession(Options{}), "enum E{A}", "type declarations require static checking")
	typedFailureWant(t, NewSession(Options{}), "E.A", "identifier not found: E")
	typedFailureWant(t, NewSession(Options{}), "match 1{E.A=>1,_=>0}", "enum patterns require static checking")
}

func TestUnifiedDotAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "enum E{Idle, Pair(i64,i64)}; let v=E.Pair(20,22); v", "E.Pair(20, 22)")
	executeTypedWant(t, s, "let f=fn()->E{E.Idle}; let E=[1,2]; E", "[1, 2]")
	typedFailureWant(t, s, "E.Idle", "ambiguous member qualifier E")
	typedFailureWant(t, s, "E.len()", "ambiguous member qualifier E")
	executeTypedWant(t, s, "f()", "E.Idle")
	executeTypedWant(t, s, "match v{E.Idle=>0,E.Pair(a,b)=>a+b}", "42")
	executeTypedWant(t, s, "match f(){E.Idle=>42,E.Pair(a,b)=>0}", "42")
	executeTypedWant(t, s, "let items=[1,2]; items.len()", "2")
}
