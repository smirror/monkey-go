package conformance

import "testing"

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
