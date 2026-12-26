package conformance

import "testing"

func TestAssociatedNumericParser(t *testing.T) {
	for source, want := range map[string]string{
		`(i64.parse("42"),i64.parse("bad"),u8.parse("256"),u128.parse("18446744073709551616"),f32.parse("1.25"))`: "(Ok(42), Err(invalid_syntax), Err(overflow), Ok(18446744073709551616), Ok(1.25))",
		`type Byte=u8;type Id=Byte;alias Key=Id;let parse=Key.parse;(parse("42"),parse("-1"))`:                    "(Ok(Id(Byte(42))), Err(overflow))",
		`["1","2x","256"].map(u8.parse)`:        "[Ok(1), Err(invalid_syntax), Err(overflow)]",
		`enum E{parse(String)};E.parse("text")`: "E.parse(text)",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestAssociatedOwnerSpecialization(t *testing.T) {
	for source, want := range map[string]string{
		`struct Box<T>{value:T};impl Box { apply<U>(x:U)->U{x} };let f=Box<i64>.apply;(f(true),f(42))`:                                                                                               "(true, 42)",
		`struct Box<T>{value:T};impl Box { answer()->i64{42} };Box<i64>.answer()`:                                                                                                                    "42",
		`struct Box<T>{value:T};impl Box { apply<U>(x:U)->U{x} };(Box<i64>.apply<Bool>(true),Box<String>.apply(42))`:                                                                                 "(true, 42)",
		`struct Box<T>{value:T};impl Box { empty()->i64{let a:Array<T>=[];a.len()} };let size=Box<String>.empty;size()`:                                                                              "0",
		`struct Box<T>{value:T};impl Box { sum(n:i64)->i64{if n==0{0}else{n+Box<T>.sum(n-1)}} };Box<Bool>.sum(9)`:                                                                                    "45",
		`struct Box<T>{value:T};impl Box { tag()->Bool{let t:Box<Option<T>>=Box<Option<T>>{value:none()};[t]==[Box<Option<i64>>{value:none()}]} };(Box<i64>.tag(),Box<String>.tag(),Box<i64>.tag())`: "(true, false, true)",
		`struct Pair<A,B>{a:A,b:B};impl Pair{ first(a:A)->A{a} };alias Partial<T>=Pair<T,String>;Partial<i64>.first(42)`:                                                                             "42",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
	for _, source := range []string{
		`struct Box<T>{x:T};impl Box{answer()->i64{42}};Box.answer()`,
		`struct Box<T>{x:T};impl Box{answer<U>()->i64{42}};Box<i64>.answer<Bool>()`,
		`fn bad<T>()->i64{0};bad<i64>()`,
	} {
		got := compareChecked(t, "print(42);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(source, got)
		}
	}
}
func TestOwnerConstants(t *testing.T) {
	const decl = `struct Box<T>{value:T};impl Box{const EMPTY:Array<T>=[];const ROW:(Array<T>,i64)=(Box<T>.EMPTY,42); count()->i64{Box<T>.EMPTY.len()} };`
	for source, want := range map[string]string{
		`const first=Box<i64>.EMPTY;alias Names=Box<String>;(first,Names.EMPTY,Box<Bool>.ROW,Names.count())`: "([], [], ([], 42), 0)",
		`let x=Box<i64>.EMPTY;let a=x.push(42);(a,Box<i64>.EMPTY)`:                                           "([42], [])",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, decl+source, want) })
	}
	for _, source := range []string{
		`Box.EMPTY`, `let x:Array<Bool>=Box<String>.EMPTY`, `impl Box{const BAD:T=1;}`,
		`impl Box{const OTHER=[];}`, `impl Box{const IMPURE=print(0);}`,
		`impl Box{const LOOP:Array<T>=Box<T>.LOOP;}`,
	} {
		got := compareChecked(t, "print(42);"+decl+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(source, got)
		}
	}
}
