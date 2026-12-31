package typecheck_test

import "testing"

func TestCheckedPropagationTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let f=fn(x:Option<i64>)->Option<i64>{some(x?+1)}; f(some(1))", "Option<i64>"},
		{"let f=fn(x:Result<i64,String>)->Result<i64,String>{ok(x?+1)}; f(ok(1))", "Result<i64,String>"},
		{"let f=fn()->Option<i64>{none()?;some(1)};f()", "Option<i64>"},
		{"let f=fn()->Result<i64,String>{ok(ok(42)?)};f()", "Result<i64,String>"},
		{"let f=fn(x:Option<Option<i64>>)->Option<i64>{some(x??)};f(some(some(42)))", "Option<i64>"},
		{"let f:fn(Option<i64>)->Option<i64>=fn(x){some(x?)};f(none())", "Option<i64>"},
		{"let f=fn<T>(x:Option<T>)->Option<T>{some(x?)};f(some(42))", "Option<i64>"},
		{"let f=fn(x:Result<i64,i64>)->Result<i64,i64|String>{ok(x?)};f(err(1))", "Result<i64,Union<String,i64>>"},
		{"let f=fn()->Option<i64>{some((if (true){return none();}else{return some(1);})?)};f()", "Option<i64>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestCheckedPropagationRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"some(1)?", "failure propagation requires a function boundary"},
		{"let f=fn(x:Option<i64>){some(x?)};", "requires a known Option or Result function result"},
		{"let f=fn(x:Option<i64>)->i64{x?};", "requires a known Option or Result function result"},
		{"let f=fn()->Option<i64>{some(1?)};", "failure propagation requires Option or Result"},
		{"let f=fn()->Option<i64>{some([1][0]?)};", "failure propagation requires Option or Result"},
		{"let f=fn()->Result<i64,String>{ok(some(1)?)};", "cannot propagate Option"},
		{"let f=fn()->Option<i64>{some(ok(1)?)};", "cannot propagate Result"},
		{"let f=fn()->Result<i64,String>{ok(err(1)?)};", "cannot assign i64 to String"},
		{"let f=fn()->Option<i64>{some((1+true)?)};", "operator + is not defined"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
