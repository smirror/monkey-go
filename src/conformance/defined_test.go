package conformance

import "testing"

func TestDefinedBaseParity(t *testing.T) {
	for source, want := range map[string]string{
		`alias A=Array<i64>; type Scores=A; let s=Scores([1,2]);let mut v=A(s);v[0]=5;(s,v)`:                                                    "(Scores([1, 2]), [5, 2])",
		`type Scores=Array<i64>;type Other=Array<i64>;let x=Scores([1]);(x==Scores([1]),[x]==[Other([1])])`:                                     "(true, false)",
		`alias A=Array<i64>;type Scores=A;method Scores.size(self){A(self).len()};Scores([1,2]).size()`:                                         "2",
		`alias Table=HashMap<i64,String>;type Index=Table; let x=Index({1:"x"});Table(x)[1]`:                                                    "x",
		`alias Raw=Option<i64>;type Maybe=Raw;let x=Maybe(none());let y=Maybe(some(42));(Raw(x),Raw(y),x==Maybe(none()))`:                       "(None, Some(42), true)",
		`alias R=Result<i64,String>;type Outcome=R;R(Outcome(err("bad")))`:                                                                      "Err(bad)",
		`alias V=i64|String;type Value=V;let x=Value(42);V(x)`:                                                                                  "42",
		`struct P{x:i64};type Wrapped=P;let a=Wrapped(P{x:42});P(a).x`:                                                                          "42",
		`enum E{Empty,Full(i64)};type Boxed=E;E(Boxed(E.Full(42)))`:                                                                             "E.Full(42)",
		`enum E{Nil,Cons(i64,E)};type Boxed=E;E(Boxed(E.Cons(42,E.Nil)))`:                                                                       "E.Cons(42, E.Nil)",
		`alias It=Iterator<i64>;type Streamed=It;It(Streamed([1,2].iter())).collect()`:                                                          "[1, 2]",
		`alias Raw=fn(lazy i64)->i64;type Job=Raw;let mut n=0;let f:Raw=fn(lazy x:i64){n+=1;42};let job=Job(f);let g=Raw(job);(g(1/0),n,g==f)`:  "(42, 1, true)",
		`alias Getter=fn()->i64;type Counter=Getter;let mut n=1;let read:Getter=fn(){n};let c=Counter(read);n=42;(Getter(c)(),Getter(c)==read)`: "(42, true)",
		`fn id<T>(x:T)->T{x};alias F=fn(i64)->i64;type Job=F;let f:F=id;F(Job(f))(42)`:                                                          "42",
		`type A=String;type B=String;let h={A("a"):1,B("a"):2,"a":3};(h[A("a")],h[B("a")],h["a"])`:                                              "(1, 2, 3)",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestDefinedBaseRejections(t *testing.T) {
	for _, source := range []string{
		"type A=Array<i64>;let a:A=[1]", "type A=Array<i64>;A([1])[0]",
		"alias L=Array<i64>;type A=L;type B=A;L(B(A([1])))", "type A=Array<i64>;A([1])==[1]",
		"type A=Array<i64>;type B=Array<i64>;A([1])==B([1])", "type A=Array<i64>;{A([1]):1}",
		"alias L=Array<i64>;L([1])", "type F=fn(i64)->i64;F(fn(x:i64){x})(42)",
		"struct P{x:i64};method P.get(self){self.x};type A=P;A(P{x:1}).get()",
	} {
		got := compareChecked(t, "print(1);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Errorf("unexpected execution %s: %+v", source, got)
		}
	}
}
