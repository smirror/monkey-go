package engine

import "testing"

func TestTypedAliasAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed:true})
	executeTypedWant(t, s, "type Id=i64;", "()")
	executeTypedWant(t, s, "let x:Id=42; x", "42")
	executeTypedWant(t, s, "type IdAlias=Id; let y:IdAlias=x; y", "42")
	typedFailureWant(t, s, "type Bad=i64; let z:Bad=\"bad\";", "cannot assign")
	typedFailureWant(t, s, "let z:Bad=1;", "unknown or unsupported type")
	typedFailureWant(t, s, "1/0; type After=i64;", "division by zero")
	executeTypedWant(t, s, "let z:After=7; z", "7")
	typedFailureWant(t, s, "type Id=String;", "duplicate or reserved type name")
	executeTypedWant(t, s, "x+y", "84")
}

func TestUncheckedTypeAliasIsRejected(t *testing.T) {
	s := NewSession(Options{})
	typedFailureWant(t, s, "type Id=i64;", "type declarations require static checking")
}
