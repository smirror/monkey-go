package typecheck_test

import "testing"

func TestOperatorUseContext(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let add = fn(a, b) { a + b }; add(1, 2)", "i64"},
		{"let add=fn(a,b){a+b};add(1,2.5)", "f64"},
		{"let add=fn(a,b){a+b};add(\"a\",\"b\")", "String"},
		{"let add=fn(a,b){a+b};let f:fn(i64,i64)->i64=add;f(4,5)", "i64"},
		{"fn inc(x)->i64{x+1}; inc", "fn(i64)->i64"},
		{"fn twice(x,y)->u16{x*y};twice", "fn(u16,u16)->u16"},
		{"fn sum(x,y)->f32{x+y};sum", "fn(f32,f32)->f32"},
		{"fn join(x,y)->String{x+y};join", "fn(String,String)->String"},
		{"fn make(x){fn(y){x+y}};let f=make(10);f(32)", "i64"},
		{"fn fact(n){if n==0 {1}else{n*fact(n-1)}};fact(5)", "i64"},
		{"fn fib(n){if n<2 {n}else{fib(n-1)+fib(n-2)}};fib(7)", "i64"},
		{"fn down(n){if n==0{0}else{down(n-1)}};down(3)", "i64"},
		{"fn inc(x){x+1};[1,2,3].map(inc)", "Array<i64>"},
		{"fn inc(x){x+1};inc(u8(42))", "u8"},
		{"fn dec(x){-1+x};dec(i16(2))", "i16"},
		{"fn plus(x){x+1};plus(f32(2.0))", "f32"},
		{"fn shift(x){x<<(1|2)};shift(u8(1))", "u8"},
		{"fn flip(x){~x};flip(u32(42))", "u32"},
		{"fn negate(x){-x};negate(3.0)", "f64"},
		{"fn less(a,b){a<b};less(4,4.5)", "Bool"},
		{"type N=u16;fn inc(x){x+1};inc(N(41))", "N"},
		{"type N=u16;fn cmp(x){x<42};cmp(N(41))", "Bool"},
		{"fn twice(lazy x){x+x};let mut n=0;twice(n+=1)+n", "i64"},
		{"fn add(x,y){x+y};fn twice(z){add(z,z)};twice(21)", "i64"},
		{"fn pair(x,y){(x+1,y)};(pair(1,true),pair(3,\"ok\"))", "Tuple<Tuple<i64,Bool>,Tuple<i64,String>>"},
		{"let mut k=0;fn f(x){k+=x};f(3)", "i64"},
		{"fn f(x){if true {x+1}else{x+2}};f(41)", "i64"},
		{"fn id(x){x};fn sum(x,y){id(x)+id(y)};sum(1,2)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestRejectInvalidOperatorContext(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let add=fn(a,b){a+b};add(true,2)", "operator + is not defined"},
		{"let add=fn(a,b){a+b};add(1,2);add(\"a\",\"b\")", "cannot assign"},
		{"fn bad(n){if n==0 {0}else{[bad(n-1)]}};bad(3)", "incompatible inferred return type"},
		{"fn sum(x,y)->f64{x+y};sum", "annotate ambiguous operands"},
		{"fn twice(x){x+x}", "annotate ambiguous operands"},
		{"fn f(x){-x};f(u8(7))", "operator - is not defined"},
		{"fn f(x){~x};f(7.0)", "operator ~ is not defined"},
		{"fn f(x){x+1}; f(u8(1)); f(i16(1))", "cannot assign"},
		{"fn f(x){x+256}; f(u8(5))", "integer literal out of range for u8"},
		{"fn f(x){x+true}; f(2)", "operator + is not defined"},
		{"fn f(x)->Bool{x+1};f(1)", "cannot assign"},
		{"fn f<T>(x:T)->T{x+x};f(1)", "operator + is not defined"},
		{"fn f(x){x<1};f(\"x\")", "operator < is not defined"},
		{"fn f(x){~x}", "annotate ambiguous operands"},
		{"fn f(x){(if true{x}else{1})+1};f(\"abc\")", "operator + is not defined"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
