package engine

import "testing"

func scalarModuleSession() *Session {
	files := memoryModules{
		"lib.mk":      `type Id u8;type Verified Id;type Email String;type Byte u8;fn ordinary(lazy n:i64)->i64{42};{"Id":Id,"Verified":Verified,"Email":Email,"Byte":Byte,"ordinary":ordinary}`,
		"other.mk":    `type Id u8;{"Id":Id}`,
		"reexport.mk": `import lib as lib;type Id lib.Id;{"Id":Id}`,
	}
	return NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
}

func TestModuleScalarConversions(t *testing.T) {
	s := scalarModuleSession()
	executeTypedWant(t, s, `import lib as lib; (lib.Id(42),lib.Verified(42),lib.Email("a"),lib.Byte(255))`, "(Id(42), Verified(Id(42)), Email(a), Byte(255))")
	executeTypedWant(t, s, `let x=lib.Id(20);let mut calls=0;let y=lib.Id(if true{calls+=1;u8(22)}else{u8(0)});(x+y,calls)`, "(Id(42), 1)")
	executeTypedWant(t, s, `(lib.Id(lib.Verified(x)),lib.ordinary(1/0))`, "(Id(20), 42)")
	executeTypedWant(t, s, `import reexport as re;lib.Id(1)==underlying(re.Id(1))`, "true")
	executeTypedWant(t, s, `import other as other;[lib.Id(1)]==[other.Id(1)]`, "false")
	typedFailureWant(t, s, `lib.Id(other.Id(1))`, "cannot convert")
	typedFailureWant(t, s, `let v=lib.Id`, "unknown field")
}
func TestModuleScalarQualifierBoundary(t *testing.T) {
	s := scalarModuleSession()
	executeTypedWant(t, s, `import lib as lib; ()`, "()")
	typedFailureWant(t, s, `let mut m=lib;m.Id(42)`, "immutable eager module binding")
	typedFailureWant(t, s, `fn load(){import lib as m; m};load().Id(42)`, "immutable eager module binding")
	typedFailureWant(t, s, `lib.Id()`, "wrong number of arguments")
	typedFailureWant(t, s, `lib.Id(256)`, "out of range")
}
func TestDefinedNumericParseModules(t *testing.T) {
	s := scalarModuleSession()
	executeTypedWant(t, s, `import lib as lib;(lib.Id.parse("255"),lib.Verified.parse("42"),lib.Id.parse("256"),lib.Id.parse("bad"))`, "(Ok(Id(255)), Ok(Verified(Id(42))), Err(overflow), Err(invalid_syntax))")
	executeTypedWant(t, s, `fn parse(s:String)->Result<lib.Verified,String>{let n=lib.Verified.parse(s)?;ok(n+1)};(parse("41"),parse("bad"))`, "(Ok(Verified(Id(42))), Err(invalid_syntax))")
}

func TestQualifiedCompositeConversions(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{
		"base.mk": `type Scores Array<i64>;{"Scores":Scores}`,
	}}})
	executeTypedWant(t, s, `import base as lib;let a=lib.Scores([1,2]);underlying(a)`, "[1, 2]")
	executeTypedWant(t, s, `const x=lib.Scores([42]);underlying(x)`, "[42]")
}
