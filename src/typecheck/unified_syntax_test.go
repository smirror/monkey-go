package typecheck_test

import "testing"

const readerTypes = `
interface Reader { read(self) -> i64 }
struct Number { value:i64 }
impl Number: Reader { read(self){self.value} }
enum Signal { Empty,Value(i64) }
impl Signal: Reader { read(self){match self{Signal.Empty=>0,Signal.Value(n)=>n}} }
`

func TestNamedInterfaceBounds(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"fn compare<A: Reader,B: Reader>(a:A,b:B){a.read()==b.read()}; compare(Number{value:42},Signal.Value(42))", "Bool"},
		{"fn double<R:Reader>(x:R){x.read()*2}; double(Number{value:21})", "i64"},
		{"fn keep<R:Reader>(x:R){x}; keep(Number{value:42})", "Number"},
		{"fn keep<T,R:Reader>(x:T,reader:R)->T{x}; keep<String,Signal>(\"s\",Signal.Empty)", "String"},
		{"fn read<R:Reader>(x:R){x.read()}; let f:fn<R:Reader>(R)->i64=read; f(Signal.Value(42))", "i64"},
		{"let f=fn<R:Reader>(x:R){x.read()}; f(Number{value:42})", "i64"},
		{"fn rec<T,R:Reader>(x:T,r:R,n:i64)->T{if n==0{x}else{rec<T,R>(x,r,n-1)}}; rec<i64,Signal>(42,Signal.Empty,2)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, readerTypes+tc.source, tc.want) })
	}
}

func TestNamedInterfaceBoundRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"fn f<R:Reader>(x:R){x.read()}; f(42)", "does not satisfy interface Reader"},
		{"struct Fake{value:i64}; method Fake.read(self){self.value}; fn f<R:Reader>(x:R){x.read()}; f(Fake{value:42})", "missing explicit impl"},
		{"fn same<T:Reader>(a:T,b:T){a.read()==b.read()}; same(Number{value:1},Signal.Value(1))", "cannot assign"},
		{"fn f<R:Missing>(x:R){x}", "unknown interface constraint"},
		{"fn f<R:Reader>(x:R){x.other()}", "has no method other"},
		{"fn f<R:Reader>(x:R){x.read()}; f<Number,Number>(Number{value:42})", "wrong number of type arguments"},
		{"let r:Reader=Number{value:42}", "only a generic constraint"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, readerTypes+tc.source, tc.want) })
	}
}

func TestUnifiedTagsAndConversions(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"Option.Some(42)", "Option<i64>"},
		{"Option.None", "None"},
		{"Option<u8>.Some(255)", "Option<u8>"},
		{"Result<i64,String>.Ok(42)", "Result<i64,String>"},
		{"Result.Err(\"bad\")", "Result<Never,String>"},
		{"let r:Result<i64,String>=Result.Ok(42); match r{Result.Ok(x)=>x,Result.Err(_)=>0}", "i64"},
		{"let x=[42][0]; if x!=Option.None{x+1}else{0}", "i64"},
		{"fn f(x:Option<i64>)->Option<i64>{let n=x?; Option.Some(n+1)}; f(Option.Some(41))", "Option<i64>"},
		{"i64(\"42\")", "i64"},
		{"u128(\"340282366920938463463374607431768211455\")", "u128"},
		{"f64(true)", "f64"},
		{"int(-3.9)", "i64"},
		{"float(true)", "f64"},
		{"string(42)", "String"},
		{"u8(255)", "u8"},
		{"let i64=fn(x:Bool){x}; i64(true)", "Bool"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	for _, tc := range []struct{ source, want string }{
		{"Option.Ok(42)", "unknown Option/Result tag"},
		{"Option.Some", "wrong number of arguments"},
		{"Option.Some(1,2)", "wrong number of arguments"},
		{"Option<u8>.Some(true)", "cannot assign"},
		{"Result.Ok()", "wrong number of arguments"},
		{"i64(true,false)", "wrong number of arguments"},
		{"i64([1])", "cannot convert"},
		{"String(42)", "use string(value)"},
		{"u8.from(42)", "unknown type member"},
		{"struct N{value:i64}; N(1)", "not a scalar conversion target"},
		{"let Option=1; Option.Some(42)", "ambiguous member qualifier"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
