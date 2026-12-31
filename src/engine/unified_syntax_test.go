package engine

import "testing"

func TestUnifiedSyntaxEndToEnd(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `
interface Reader { read(self) -> i64 }
struct Number { value:i64 }
enum Signal { Empty, Value(i64) }
impl Number: Reader { read(self){self.value} }
impl Signal: Reader { read(self){match self{Signal.Empty=>0,Signal.Value(n)=>n}} }
fn compare<A:Reader,B:Reader>(a:A,b:B){a.read()==b.read()}
macro twice(x){x+x}
let n=Number{value:twice(21)}
compare(n,Signal.Value(42))
`, "true")
	executeTypedWant(t, s, "struct Box<T> { value:T }; method Box<i64>.double(self){self.value*2}; Box{value:21}.double()", "42")
	executeTypedWant(t, s, "fn keep<T,R:Reader>(x:T,reader:R)->T{x}; keep<String,Number>(\"text\",n)", "text")
	executeTypedWant(t, s, "fn read<R:Reader>(x:R){x.read()}; let f:fn<R:Reader>(R)->i64=read; f(Signal.Value(42))", "42")
	executeTypedWant(t, s, "let a=Option.Some(42); match a{Option.Some(v)=>v,Option.None=>0}", "42")
	executeTypedWant(t, s, "let r:Result<i64,String>=Result.Err(\"bad\"); match r{Result.Ok(v)=>v,Result.Err(_)=>42}", "42")
	executeTypedWant(t, s, "let x=[42][0]; if x!=Option.None{x}else{0}", "42")
	executeTypedWant(t, s, "fn f(x:Option<i64>)->Option<i64>{let n=x?;Option.Some(n+1)}; (f(Option.Some(41)),f(Option.None))", "(Some(42), None)")
	executeTypedWant(t, s, "let some=fn(x:i64){0}; Option.Some(42).unwrapOr(0)", "42")
	executeTypedWant(t, s, "(i64(\"42\"),string(42),u8(255),f32(0.5))", "(42, 42, 255, 0.5)")
	executeTypedWant(t, s, "u8(42)", "42")
	typedFailureWant(t, s, "u8(256)", "integer conversion overflow")
	typedFailureWant(t, s, "compare(n,42)", "does not satisfy interface Reader")
	executeTypedWant(t, s, "compare(n,Signal.Value(42))", "true")
}

func TestUnifiedUncheckedSyntax(t *testing.T) {
	s := NewSession(Options{})
	for _, tc := range []struct{ source, want string }{
		{"macro twice(x){x+x}; if true {twice(21)}else{0}", "42"},
		{"match Option.Some(42){Option.Some(v)=>v,Option.None=>0}", "42"},
		{"match Result.Err(\"bad\"){Result.Ok(v)=>v,Result.Err(_)=>42}", "42"},
		{"i64(\"42\")", "42"},
		{"u8(42)", "42"},
	} {
		assertValue(t, s.Execute("unified.mk", tc.source), tc.want)
	}
}

func TestStandardTagShortConstructors(t *testing.T) {
	for _, options := range []Options{{}, {Typed: true}} {
		s := NewSession(options)
		for _, tc := range []struct{ source, want string }{
			{"(some(42)==Option.Some(42),none()==Option.None,ok(42)==Result.Ok(42),err(\"bad\")==Result.Err(\"bad\"))", "(true, true, true, true)"},
			{"match some(42){Option.Some(v)=>v,Option.None=>0}", "42"},
		} {
			if options.Typed {
				executeTypedWant(t, s, tc.source, tc.want)
			} else {
				assertValue(t, s.Execute("tags.mk", tc.source), tc.want)
			}
		}
		if options.Typed {
			executeTypedWant(t, s, "let r:Result<i64,String>=ok(42); match r{Result.Ok(v)=>v,Result.Err(_)=>0}", "42")
		}
	}
}

func TestStandardScalarConversionAliases(t *testing.T) {
	for _, options := range []Options{{}, {Typed: true}} {
		s := NewSession(options)
		for _, tc := range []struct{ source, want string }{
			{"(int(-3.9)==i64(-3.9),int(\"0012\")==i64(\"0012\"),int(true)==i64(true))", "(true, true, true)"},
			{"(float(\"1.25e2\")==f64(\"1.25e2\"),float(true)==f64(true),float(42)==f64(42))", "(true, true, true)"},
			{`(string(1.0),string(false),string(42))`, "(1.0, false, 42)"},
			{"(type(int(1)),type(i64(1)),type(float(1)),type(f64(1)),type(string(1)))", "(INTEGER, INTEGER, FLOAT, FLOAT, STRING)"},
			{`(int(u8(255))==i64(u8(255)),float(f32(0.5))==f64(f32(0.5)),string(u8(255))=="255")`, "(true, true, true)"},
		} {
			if options.Typed {
				executeTypedWant(t, s, tc.source, tc.want)
			} else {
				assertValue(t, s.Execute("conversions.mk", tc.source), tc.want)
			}
		}
		typedFailureWant(t, s, `String(42)`, "use string(value)")
		for _, source := range []string{"int(\"9223372036854775808\")", "i64(\"9223372036854775808\")"} {
			typedFailureWant(t, s, source, "integer conversion overflow")
		}
	}
}
