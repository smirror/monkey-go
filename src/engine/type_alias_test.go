package engine

import "testing"

func TestTypedAliasAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed:true})
	executeTypedWant(t, s, "alias Id=i64;", "()")
	executeTypedWant(t, s, "let x:Id=42; x", "42")
	executeTypedWant(t, s, "alias IdAlias=Id; let y:IdAlias=x; y", "42")
	typedFailureWant(t, s, "alias Bad=i64; let z:Bad=\"bad\";", "cannot assign")
	typedFailureWant(t, s, "let z:Bad=1;", "unknown or unsupported type")
	typedFailureWant(t, s, "1/0; alias After=i64;", "division by zero")
	executeTypedWant(t, s, "let z:After=7; z", "7")
	typedFailureWant(t, s, "alias Id=String;", "duplicate or reserved type name")
	executeTypedWant(t, s, "x+y", "84")
}

func TestUncheckedTypeAliasIsRejected(t *testing.T) {
	s := NewSession(Options{})
	typedFailureWant(t, s, "alias Id=i64;", "type declarations require static checking")
}

func TestAliasMigrationKeepsNominalAndLegacyIdentity(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"alias Legacy=i64; alias Id=Legacy; let n:Id=42; Legacy(n)","42")
	executeTypedWant(t,s,"struct Point{x:i64}; alias Position=Point; let p=new Position{x:42}; p.x","42")
	executeTypedWant(t,s,"enum E{A(i64)}; alias Tag=E; match Tag.A(42){E.A(n)=>n}","42")
	executeTypedWant(t,s,"let alias=fn(x:i64){x+1}; alias(41)","42")
	executeTypedWant(t,s,"type(42)","INTEGER")
}
