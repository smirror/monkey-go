package typecheck_test

import "testing"

func TestIndependentTypes(t *testing.T) {
	checkType(t, `type Id i64; let x:Id=42; x`, "Id")
	checkType(t, `type Id i64; type Entry Tuple<Id,String>; let e=Entry((Id(42),"x")); underlying(e)`, "Tuple<Id,String>")
	checkType(t, `type Num f64; let x:Num=42; x`, "Num")
	checkType(t, `type Id i64; let Id="text"; let x:Id=42; x`, "Id")
	checkType(t, `type Id i64; let f=fn<T>(x:T)->T{x}; f<Id>(42)`, "Id")
	checkType(t, `let f:fn<T>(T)->T=fn<U>(x:U)->U{x}; f<i64>(42); f<String>("x")`, "String")
	checkType(t, `type X Option<i64>; type Y X; let x=Y(X(none())); underlying(x)`, "X")
	checkType(t, `type X i64; type(42)`, "String")
	checkType(t, `type X i64;`, "Unit")
	checkType(t, `type Id i64; const id:Id=42; const n=underlying(id); n`, "i64")
	checkType(t, `type Id i64; impl Id { get(self)->i64 { underlying(self) } }; Id(42).get()`, "i64")
}

func TestIndependentTypeErrors(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{`type A A`, "unknown or unsupported type"},
		{`type A B; type B i64`, "unknown or unsupported type"},
		{`type A i64; type A String`, "duplicate or reserved type name"},
		{`type Array i64`, "duplicate or reserved type name"},
		{`type A i64; let x:A<String>=1`, "takes no type arguments"},
		{`type A i64; let x:A="bad"`, "cannot assign String to A"},
		{`type T i64; let f=fn<T>(x:T)->T{x}`, "invalid or reserved type parameter name"},
		{`if (true) { type A i64; }`, "type declarations must be direct top-level statements"},
		{`type UserId i64; type OrderId i64; let user:UserId=42; let order:OrderId=user`, "cannot assign UserId to OrderId"},
		{`type UserId i64; let n:i64=1; let u:UserId=n`, "cannot assign i64 to UserId"},
		{`type UserId i64; let u:UserId=1; let n:i64=u`, "cannot assign UserId to i64"},
		{`underlying(42)`, "underlying requires an independent type"},
		{`underlying()`, "wrong number of arguments"},
		{`let underlying=fn(x:i64){x};const n=underlying(42)`, "not allowed in a constant expression"},
	} {
		reject(t, tc.source, tc.message)
	}
}
