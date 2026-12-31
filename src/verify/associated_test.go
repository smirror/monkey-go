package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestVerifyAssociatedMembers(t *testing.T) {
	for source, want := range map[string]verify.Status{
		`const base=40;struct Point{x:i64};impl Point{const N=base+2;make(x:i64)->Point{Point{x:x}}};fn f(){Point.make(Point.N).x==42}`:                 verify.Verified,
		`type N i64;impl N{const ONE=N(1);id<U>(x:U)->U{x}};fn f(x:N){N.id<N>(x)==x && i64(N.ONE)==1}`:                                                  verify.Verified,
		`struct Box<T>{x:T};impl Box{const EMPTY:Array<T>=[];size()->i64{Box<T>.EMPTY.len()}};fn f(){Box<String>.size()==0 && Box<i64>.EMPTY.len()==0}`: verify.Verified,
		`struct Box<T>{x:T};impl Box{add(x:i64)->i64{x+1}};fn f(x:i64){Box<i64>.add(x)>x}`:                                                              verify.Failed,
		`struct Pair<A,B>{a:A,b:B};impl Pair{first<U>(x:A,y:U)->A{x}};fn f(x:i64){Pair<i64,String>.first<Bool>(x,true)==x}`:                             verify.Verified,
		`type Id u8;fn f(){let a:Result<Id,String>=ok(Id(42));Id.parse("42")==a}`:                                                                       verify.Verified,
		`fn f(){let a:Result<u8,String>=err("overflow");u8.parse("256")==a}`:                                                                            verify.Verified,
		`fn f(){let a:Result<i64,String>=err("invalid_syntax");i64.parse("x")==a}`:                                                                      verify.Verified,
		`fn f(){f32.parse("1.25")==f32.parse("1.250") && f64.parse("-0")==f64.parse("0")}`:                                                              verify.Verified,
	} {
		t.Run(source, func(t *testing.T) {
			q := build(t, source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, want)
		})
	}
}

func TestRejectIntrinsicWitnessProofs(t *testing.T) {
	const header = `interface Sized{len(self)->i64};impl [i64]:Sized{};`
	for source, reason := range map[string]string{
		`fn size<T:Sized>(v:T){v.len()};fn f(){size([1])}`: "builtin interface dispatch",
		`fn f(){let v:dyn Sized=[1];v.len()}`:              "builtin dynamic packing",
	} {
		checked := engine.AnalyzeTypes("witness.mk", header+source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := verify.Build(checked, verify.Options{Function: "f"}); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: expected %q, got %v", source, reason, err)
		}
	}
}

func TestSymbolicParseRejected(t *testing.T) {
	checked := engine.AnalyzeTypes("associated.mk", `fn f(s:String){i64.parse(s)}`)
	if _, err := verify.Build(checked, verify.Options{Function: "f"}); err == nil || !strings.Contains(err.Error(), "symbolic numeric parse") {
		t.Fatal(err)
	}
}
