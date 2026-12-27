package typecheck_test

import "testing"

func TestReceiverCallbackTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`some(1).map(fn(x){x>0})`, `Option<Bool>`},
		{`none().map(fn(x:i64){x>0})`, `Option<Bool>`},
		{`some(1).andThen(fn(x){none()})`, `None`},
		{`none().andThen(fn(x:i64){some(x)})`, `Option<i64>`},
		{`some(1).orElse(fn(){none()})`, `Option<i64>`},
		{`none().orElse(fn(){some(1)})`, `Option<i64>`},
		{`let r:Result<i64,String>=ok(1);r.map(fn(x){x>0})`, `Result<Bool,String>`},
		{`let r:Result<i64,String>=err("err");r.mapErr(fn(e){e.len()})`, `Result<i64,i64>`},
		{`let seed:i64|String="seed";range(0).iter().fold(seed,fn(a,x){42})`, `Union<String,i64>`},
		{`fn combine<T>(a:T,b:T)->T{b};[1].iter().fold(0,combine)`, `i64`},
		{`range(2).iter().find(fn(n){n==1})`, `Option<i64>`},
		{`range(2).iter().any(fn(n){n==1})`, `Bool`},
		{`range(2).iter().all(fn(n){n==1})`, `Bool`},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestReceiverCallbackErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`some(1).andThen(fn(x){x})`, `callback must return Option`},
		{`none().orElse(fn(){false})`, `callback must return Option`},
		{`some(1).orElse(fn(x){some(x)})`, `arity 0`},
		{`[1].andThen(fn(x){x})`, `requires Result or Option`},
		{`some(1).map(1)`, `arity 1`},
		{`none().map(1)`, `arity 1`},
		{`some(1).mapErr(fn(x){x})`, `mapErr requires Result`},
		{`err(1).mapErr(1)`, `arity 1`},
		{`[1].find(fn(x){true})`, `requires Iterator`},
		{`[1].iter().fold(0,1)`, `arity 2`},
		{`[1].iter().all(fn(x){x})`, `Bool`},
		{`[1].iter().any(missing)`, `missing`},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
