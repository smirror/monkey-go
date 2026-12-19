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

func TestBlockAndSignatureSeparators(t *testing.T) {
	checkValue(t, `match 2 { 0 => { 0 } 1 => { 1 }, n if n == 2 => { n+40 } _ => 3, }`, "42")
	checkValue(t, `interface Pair {
            left(self) -> i64 // a newline ends the signature
            right(self) -> i64;
        }
        struct P {}
        impl P:Pair { left(self){20} right(self){22} }
        fn sum[T:Pair](x:T){x.left()+x.right()}
        sum(P{})`, "42")
}
