package engine

import "testing"

func TestDefinedNumericExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type UserId i64; type OrderId i64; let a:UserId=1; let b=UserId(2); a+b`, "UserId(3)")
	executeTypedWant(t, s, `(a+1,1+a,-a,b-a,b*2,b/2,b%2)`, "(UserId(2), UserId(2), UserId(-1), UserId(1), UserId(4), UserId(1), UserId(0))")
	executeTypedWant(t, s, `(a==1,1==a,a<b,2>=b,a!=b)`, "(true, true, true, true, true)")
	executeTypedWant(t, s, `(i64(a),int(b),type(a),UserId(a))`, "(1, 2, DEFINED, UserId(1))")
	executeTypedWant(t, s, `let mut n:UserId=10; let snapshot=n; n+=2; (n,snapshot)`, "(UserId(12), UserId(10))")
	executeTypedWant(t, s, `method UserId.next(self)->UserId{self+1}; a.next()`, "UserId(2)")
	executeTypedWant(t, s, `let h={1:"primitive",UserId(1):"user",OrderId(1):"order"}; (h.len(),h[1],h[UserId(1)],h[OrderId(1)])`, "(3, primitive, user, order)")
	executeTypedWant(t, s, `(h.keys(),h.values())`, "([1, UserId(1), OrderId(1)], [primitive, user, order])")
	executeTypedWant(t, s, `let m:HashMap<UserId,String>={1:"one"}; m[1]`, "one")
	executeTypedWant(t, s, `let xs:Array<UserId>=[1,2]; xs.map(fn(x){x+1})`, "[UserId(2), UserId(3)]")
	executeTypedWant(t, s, `(some(a), ok(a), [a].get(0).unwrapOr(a))`, "(Some(UserId(1)), Ok(UserId(1)), UserId(1))")
	executeTypedWant(t, s, `type Byte u8; let byte:Byte=255; Byte(42)`, "Byte(42)")
	typedFailureWant(t, s, `byte+1`, "overflow")
	executeTypedWant(t, s, `type Wide u128; let w:Wide=18446744073709551616; w+1`, "Wide(18446744073709551617)")
	executeTypedWant(t, s, `type Money f64; let money:Money=-2; money+1`, "Money(-1.0)")
	executeTypedWant(t, s, `type Small f32; let small:Small=1.25; small*2`, "Small(2.5)")
	for _, tc := range []struct{ source, want string }{
		{`let wrong:i64=a`, "cannot assign"},
		{`a+i64(1)`, "operator"},
		{`a==i64(1)`, "operator"},
		{`a+OrderId(1)`, "operator"},
		{`OrderId(a)`, "cannot convert"},
		{`let bad:Byte=256`, "out of range"},
		{`type Bad Never`, "supported closed value type"},
		{`let bad={money:1}`, "hashable"},
		{`const bad:UserId=1;bad=2`, "immutable binding"},
		{`OrderId(1).next()`, "unknown method"},
	} {
		typedFailureWant(t, s, tc.source, tc.want)
	}
}
