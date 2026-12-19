package conformance

import "testing"

func TestTrailingCommaValues(t *testing.T) {
	checkValue(t, `fn id[T,](x:T,)->T{x}
        let a:Array[i64,] = [id[i64,](42,),]
        match a.get(0,) { Option.Some(x,) => x, None => 0 }`, "42")
	checkValue(t, `macro inc(x,){x+1}
        let f:fn(i64,)->i64 = fn(n:i64,){inc(n,)}
        f(41,)`, "42")
	checkValue(t, `enum E[T,] { A(T,), B }
        match E[i64,].A(42,) { E[i64,].A(x,) => x, E[i64,].B => 0 }`, "42")
}
