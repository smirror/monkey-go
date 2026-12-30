package engine

import "testing"

func TestContextualConversionCallbacks(t *testing.T) {
	for _, typed := range []bool{false, true} {
		for _, tc := range []struct{ source, want string }{
			{`["10","20"].map(int)`, "[10, 20]"},
			{`[1,2].map(float)`, "[1.0, 2.0]"},
			{`[true,false].map(string)`, "[true, false]"},
			{`"  3,1,2  ".trim().split(",").map(int).filter(fn(x){x>1}).sort()`, "[2, 3]"},
			{`let int=fn(x){false}; [1,2].map(int)`, "[false, false]"},
		} {
			t.Run(tc.source, func(t *testing.T) {
				executeTypedWant(t, NewSession(Options{Typed: typed}), tc.source, tc.want)
			})
		}
	}
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let f:fn(String)->i64=int; f("42")`, "42")
	executeTypedWant(t, s, `["10","20"].map(f)`, "[10, 20]")
	executeTypedWant(t, s, `let empty:Array<String>=[]; empty.map(int)`, "[]")
	executeTypedWant(t, s, `let wide:Array<u128>=[18446744073709551616]; wide.map(string)`, "[18446744073709551616]")
	typedFailureWant(t, s, `[()].map(int)`, "cannot convert")
	typedFailureWant(t, s, `[1].filter(int)`, "cannot assign")
	typedFailureWant(t, s, `[2,1].sort(int)`, "unary eager callable")
	typedFailureWant(t, s, `let bad:fn(lazy String)->i64=int`, "unary eager callable")
	typedFailureWant(t, s, `let bad:fn(String)->String=int`, "cannot assign")
	typedFailureWant(t, s, `let bad=int`, "no static type for int")
}
