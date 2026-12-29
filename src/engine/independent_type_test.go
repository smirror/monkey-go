package engine

import "testing"

func TestIndependentTypesAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "type Id i64;", "()")
	executeTypedWant(t, s, "let x:Id=42; x", "Id(42)")
	executeTypedWant(t, s, "type Verified Id; let y=Verified(x); underlying(y)", "Id(42)")
	typedFailureWant(t, s, `type Bad i64; let z:Bad="bad";`, "cannot assign")
	typedFailureWant(t, s, "let z:Bad=1;", "unknown or unsupported type")
	typedFailureWant(t, s, "1/0; type After i64;", "division by zero")
	executeTypedWant(t, s, "let z:After=7; z", "After(7)")
	typedFailureWant(t, s, "type Id String;", "duplicate or reserved type name")
	executeTypedWant(t, s, "x+underlying(y)", "Id(84)")
}

func TestUncheckedIndependentTypeIsRejected(t *testing.T) {
	typedFailureWant(t, NewSession(Options{}), "type Id i64;", "type declarations require static checking")
}

func TestIndependentTypeMigration(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, `alias Id = i64`, "alias declarations were removed")
	typedFailureWant(t, s, `type Id = i64`, "remove '='")
	typedFailureWant(t, s, `type List<T> Array<T>`, "generic independent types are not supported")
	executeTypedWant(t, s, `type Id i64; let n:Id=42; i64(n)`, "42")
	executeTypedWant(t, s, `struct Point{x:i64}; type Position Point; let p=Position(Point{x:42}); underlying(p).x`, "42")
	executeTypedWant(t, s, `enum E{A(i64)}; type Tag E; match underlying(Tag(E.A(42))){E.A(n)=>n}`, "42")
	executeTypedWant(t, s, `let alias=fn(x:i64){x+1}; alias(41)`, "42")
	executeTypedWant(t, s, `type(42)`, "INTEGER")
	executeTypedWant(t, s, `let underlying=fn(n:i64){n+1}; underlying(41)`, "42")
}
