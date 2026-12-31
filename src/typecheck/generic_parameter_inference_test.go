package typecheck_test

import "testing"

func TestExplicitGenericInferredParameters(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"fn id<T>(x)->T{x}; id", "fn<T>(T)->T"},
		{"fn id<T>(x)->T{x}; (id(42),id<String>(\"text\"))", "Tuple<i64,String>"},
		{"let id=fn<T>(x)->T{x}; id(true)", "Bool"},
		{"fn<T>(x)->T{x}(42)", "i64"},
		{"fn apply<T>(f:fn(T)->T,x){f(x)}; apply(fn(n:i64){n+1},41)", "i64"},
		{"fn choose<T>(flag,x:T,y)->T{if(flag){x}else{y}}; choose(true,42,21)", "i64"},
		{"fn pair<T>(x:T,y){let copy:T=y; (x,copy)}; pair(42,21)", "Tuple<i64,i64>"},
		{"fn keep<T>(flag,x:T){!flag; x}; keep(false,42)", "i64"},
		{"fn wrap<T>(x)->Option<T>{some(x)}; wrap(42)", "Option<i64>"},
		{"fn outer<T>(x:T){fn inner<U>(y,z:U)->T{let copy:T=y;copy}; inner(x,true)}; outer(42)", "i64"},
		{"fn repeat<T>(x,n:i64)->T{if(n==0){x}else{repeat<T>(x,n-1)}}; repeat(42,3)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestExplicitGenericInferredParameterRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"fn id<T>(x){x}", "cannot infer generic parameter type"},
		{"fn keep<T>(x:T,y){x}", "cannot infer generic parameter type"},
		{"fn keep<T>(x:T,y)->T{x}; keep(1,true)", "cannot infer generic parameter type"},
		{"fn f<T>(x)->T{42}", "cannot assign i64 to T"},
		{"fn f<T>(x:T,y){x;y+y}", "annotate ambiguous operands"},
		{"fn f<T>(x:T,y){!y;x}; f(1,2)", "cannot assign"},
		{"fn f<T>(x)->T{x}; f<i64>(true)", "cannot assign"},
		{"fn outer(x){fn inner<T>(y)->T{x}; inner(1)}", "cannot infer generic parameter type"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
