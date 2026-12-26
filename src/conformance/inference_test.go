package conformance

import "testing"

func TestContextualOperators(t *testing.T) {
	for _, tc := range []struct{ code, want string }{
		{"fn fact(n){if n==0 {1}else{n*fact(n-1)}};fact(5)", "120"},
		{"fn fib(n){if n<2 {n}else{fib(n-1)+fib(n-2)}};fib(7)", "13"},
		{"fn down(n){if n==0 {0}else{down(n-1)}};down(3)", "0"},
		{"fn make(x){fn(y){x+y}};let f=make(10);f(32)", "42"},
		{"fn inc(x){x+1};[1,2,3].map(inc)", "[2, 3, 4]"},
		{"fn shift(x){x<<(1|2)};shift(u8(1))", "8"},
		{"type N u16;fn inc(x){x+1};u16(inc(N(41)))", "42"},
		{"fn twice(lazy x){x+x};let mut n=0;twice(n+=1)+n", "5"},
		{"fn add(x,y){x+y};fn twice(z){add(z,z)};twice(21)", "42"},
		{`fn pair(x,y){(x+1,y)};(pair(1,true),pair(3,"ok"))`, "((2, true), (4, ok))"},
		{"let mut k=0;fn f(x){k+=x};f(3)", "3"},
		{"fn f(x){if true {x+1}else{x+2}};f(41)", "42"},
		{"fn add(x,y){x+y};add(1,2.5)", "3.5"},
		{`fn concat(x,y){x+y};concat("foo","bar")`, "foobar"},
	} {
		t.Run(tc.code, func(t *testing.T) { checkValue(t, tc.code, tc.want) })
	}
}

func TestOperatorErrorsBeforeEffects(t *testing.T) {
	for _, source := range []string{
		"fn bad(x){-x};bad(u8(2))", "fn overload(x){x+x}",
		`fn inc(x){x+1};inc(1);inc("s")`, "fn inc(x){x+256};inc(u8(1))",
	} {
		got := compareChecked(t, `print("early");`+source)
		if got.Stdout != "" {
			t.Errorf("%s ran before the type error: %q", source, got.Stdout)
		}
		if len(got.Diagnostics) == 0 || got.Diagnostics[0].Kind != "type" {
			t.Errorf("%s: %+v", source, got)
		}
	}
}
