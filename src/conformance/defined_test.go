package conformance

import "testing"

func TestDefinedBaseParity(t *testing.T) {
	for source, want := range map[string]string{
		`type UserId i64;type OrderId i64;let user:UserId=42;OrderId(i64(user))`:                                                                      "OrderId(42)",
		`type Id i64;const id:Id=42;const n=underlying(id);n`:                                                                                         "42",
		`type Scores Array<i64>;const scores=Scores([42]);const xs=underlying(scores);xs`:                                                                  "[42]",
		`type Id i64;let mut n=0;let x=underlying(Id(n+=1));(x,n)`:                                                                                    "(1, 1)",
		`type UserId i64;type Verified UserId;underlying(Verified(42))`:                                                                               "UserId(42)",
		`let underlying=fn(n:i64){n+1};underlying(41)`:                                                                                                "42",
		`type Scores Array<i64>; let s=Scores([1,2]);let mut v=underlying(s);v[0]=5;(s,v)`:                                                            "(Scores([1, 2]), [5, 2])",
		`type Scores Array<i64>;type Other Array<i64>;let x=Scores([1]);(x==Scores([1]),[x]==[Other([1])])`:                                           "(true, false)",
		`type Scores Array<i64>;method Scores.size(self){underlying(self).len()};Scores([1,2]).size()`:                                                "2",
		`type Index HashMap<i64,String>; let x=Index({1:"x"});underlying(x)[1]`:                                                                       "x",
		`type Maybe Option<i64>;let x=Maybe(none());let y=Maybe(some(42));(underlying(x),underlying(y),x==Maybe(none()))`:                             "(None, Some(42), true)",
		`type Outcome Result<i64,String>;underlying(Outcome(err("bad")))`:                                                                             "Err(bad)",
		`type Value i64|String;let x=Value(42);underlying(x)`:                                                                                         "42",
		`struct P{x:i64};type Wrapped P;let a=Wrapped(P{x:42});P(a).x`:                                                                                "42",
		`enum E{Empty,Full(i64)};type Boxed E;E(Boxed(E.Full(42)))`:                                                                                   "E.Full(42)",
		`enum E{Nil,Cons(i64,E)};type Boxed E;E(Boxed(E.Cons(42,E.Nil)))`:                                                                             "E.Cons(42, E.Nil)",
		`type Streamed Iterator<i64>;underlying(Streamed([1,2].iter())).collect()`:                                                                    "[1, 2]",
		`type Job fn(lazy i64)->i64;let mut n=0;let f:fn(lazy i64)->i64=fn(lazy x:i64){n+=1;42};let job=Job(f);let g=underlying(job);(g(1/0),n,g==f)`: "(42, 1, true)",
		`type Counter fn()->i64;let mut n=1;let read:fn()->i64=fn(){n};let c=Counter(read);n=42;(underlying(c)(),underlying(c)==read)`:                "(42, true)",
		`fn id<T>(x:T)->T{x};type Job fn(i64)->i64;let f:fn(i64)->i64=id;underlying(Job(f))(42)`:                                                      "42",
		`type A String;type B String;let h={A("a"):1,B("a"):2,"a":3};(h[A("a")],h[B("a")],h["a"])`:                                                    "(1, 2, 3)",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestDefinedBaseRejections(t *testing.T) {
	for _, source := range []string{
		"alias Id = i64", "type Id = i64", "type List<T> Array<T>",
		"type UserId i64;type OrderId i64;let user:UserId=42;let order:OrderId=user",
		"type UserId i64;type OrderId i64;fn lookup(id:UserId){42};lookup(OrderId(1))",
		"type UserId i64;let user:UserId=42;let n:i64=user",
		"let underlying=fn(n:i64){n};const n=underlying(1)", "underlying()", "underlying(42,43)",
		"type A Array<i64>;let a:A=[1]", "type A Array<i64>;A([1])[0]",
		"type A Array<i64>;type B A;let xs:Array<i64>=underlying(B(A([1])))", "type A Array<i64>;A([1])==[1]",
		"type A Array<i64>;type B Array<i64>;A([1])==B([1])", "type A Array<i64>;{A([1]):1}",
		"underlying([1])", "type F fn(i64)->i64;F(fn(x:i64){x})(42)",
		"struct P{x:i64};method P.get(self){self.x};type A P;A(P{x:1}).get()",
	} {
		got := compareChecked(t, "print(1);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Errorf("unexpected execution %s: %+v", source, got)
		}
	}
}
