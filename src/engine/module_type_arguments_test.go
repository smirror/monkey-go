package engine

import (
	"monkey-go/src/ast"
	"testing"
)

func TestExplicitModuleTypeArguments(t *testing.T) {
	files := memoryModules{"lib.mk": `
enum Choice<T>{Empty,Value(T)}
struct Box<T>{value:T}
enum Hidden<T>{Value(T)}
fn identity<T>(x:T){x}
fn keep<T>(lazy x:T,y:T)->T{y}
fn inferred(x){x}
fn mono(x:i64){x}
{"Choice":Choice,"Box":Box,"identity":identity,"keep":keep,"inferred":inferred,"mono":mono,"values":[42],"functions":(fn(x:i64){x},fn(x:i64){x+1})}
`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; type(lib.identity<u8>(42))`, "U8")
	executeTypedWant(t, s, `let u8="shadow"; type(lib.identity<u8>(42))`, "U8")
	executeTypedWant(t, s, `let c=lib.Choice<u8>.Value(42); match c{lib.Choice<u8>.Empty=>"empty",lib.Choice<u8>.Value(v)=>type(v)}`, "U8")
	executeTypedWant(t, s, `let c=lib.Choice<u8>.Empty; match c{lib.Choice<u8>.Empty=>42,lib.Choice<u8>.Value(v)=>i64(v)}`, "42")
	executeTypedWant(t, s, `let c=lib.identity<lib.Choice<u8>>(lib.Choice<u8>.Value(42)); match c{lib.Choice<u8>.Empty=>0,lib.Choice<u8>.Value(v)=>i64(v)}`, "42")
	executeTypedWant(t, s, `let c=lib.Choice<lib.Box<u8>>.Value(lib.Box<u8>{value:42}); match c{lib.Choice<lib.Box<u8>>.Empty=>0,lib.Choice<lib.Box<u8>>.Value(b)=>i64(b.value)}`, "42")
	executeTypedWant(t, s, `let alias=lib; alias.identity<String>("text")`, "text")
	executeTypedWant(t, s, `lib.identity<fn(i64)->i64>(fn(x:i64){x+1})(41)`, "42")
	executeTypedWant(t, s, `lib.keep<i64>(1/0,42)`, "42")
	executeTypedWant(t, s, `let i=0; lib.values[i]`, "42")
	// A substituted literal in a tuple coordinate remains an ordinary
	// value index even if a type-argument candidate was initially parsed.
	executeTypedWant(t, s, `macro invoke(index){lib.functions[index](42)}; invoke(0)`, "42")
	for _, tc := range []struct{ source, want string }{
		{`lib.Choice<u8,i64>.Empty`, "invalid type arguments"},
		{`lib.Choice<String>.Value(1)`, "cannot assign"},
		{`lib.Choice<Missing>.Value(1)`, "unknown or unsupported type"},
		{`lib.Hidden<u8>.Value(1)`, "unknown field Hidden"},
		{`lib.identity<String>(1)`, "cannot assign"},
		{`lib.identity<i64,u8>(1)`, "wrong number of type arguments"},
		{`lib.identity<Missing>(1)`, "unknown or unsupported type"},
		{`lib.mono<i64>(1)`, "require declared generic parameters"},
		{`lib.inferred<i64>(1)`, "require declared generic parameters"},
		{`let mut changing=lib; changing.Choice<u8>.Empty`, "immutable eager module binding"},
		{`lib.functions[i](42)`, "cannot call"},
		{`lib.values[missing]().len()`, "identifier not found: missing"},
		{`lib.values<fn(i64)->i64>()`, "type-only arguments require"},
	} {
		typedFailureWant(t, s, tc.source, tc.want)
	}
	executeTypedWant(t, s, `lib.identity<i64>(42)`, "42")
}

func TestMemberBracketDoesNotCaptureUnusedValueAlternative(t *testing.T) {
	a := NewTypeSessionWithModules(ModuleOptions{Source: memoryModules{"lib.mk": `fn identity<T>(x:T){x}; {"identity":identity}`}})
	result := a.Analyze("entry.mk", `import lib as lib; let u8=7; fn f(){lib.identity<u8>(42)}; f()`)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	shadow := result.Analysis.Program.Statements[1].(*ast.LetStatement).Name
	id := result.Analysis.Declarations[shadow]
	fn := result.Analysis.Program.Statements[2].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
	frame := result.Analysis.Frames[result.Analysis.Functions[fn]]
	if _, captured := frame.Captures[id]; captured {
		t.Fatal("type argument captured the discarded value coordinate")
	}
}
