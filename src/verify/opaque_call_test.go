package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestOpaqueCalls(t *testing.T) {
	const visible = dispatchPrelude + `let known:dyn R=P{x:42};`
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(cb:fn(i64)->i64,x:i64)->Bool requires{x>=0}{x>=0 || cb(x)==x}`, verify.Verified},
		{`fn f(cb:fn(i64)->i64,x:i64){x>=0 || cb(x)==x}`, verify.Failed},
		{`fn f(cb:fn(i64)->i64){let alias=cb; alias(42);true}`, verify.Failed},
		{`fn f(cb:fn(i64)->i64){cb(1)==cb(1)}`, verify.Failed},
		{`fn g(cb:fn(i64)->i64,v:Option<i64>)->Option<i64>{some(cb(v?))};fn f(cb:fn(i64)->i64){g(cb,none())==none()}`, verify.Verified},
		{`fn g(cb:fn(i64)->i64,v:Option<i64>)->Option<i64>{some(cb(1/0+v?))};fn f(cb:fn(i64)->i64){g(cb,none())==none()}`, verify.Failed},
		{`fn f(cb:fn(i64)->Bool){cb(1) || true}`, verify.Failed},
		{`fn f(cb:fn(i64)->i64){[1].map(cb).size()==1}`, verify.Failed},
		{`fn f(cb:fn(i64)->Bool,x:Tensor<i64>){x.size()!=0 || x.map(cb).shape()==x.shape()}`, verify.Verified},
		{`fn f(cb:fn(i64)->Bool,x:Array<i64>){x.map(cb).len()==x.len()}`, verify.Failed},
		{`fn f(cb:fn(i64)->Bool){Tensor.zeros<i64>([2,0]).map(cb).shape()==[2,0]}`, verify.Verified},
		{`fn f(cb:fn(i64)->Bool){Tensor.zeros<i64>([]).map(cb).size()==1}`, verify.Failed},
		{`fn f(cb:fn(i64)->Bool){Tensor.zeros<i64>([-1,0]).map(cb).size()==0}`, verify.Failed},
		{`interface R{read(self)->i64};fn f(v:dyn R){v==v}`, verify.Verified},
		{`interface R{read(self)->i64};fn f(v:dyn R){v.read()==42}`, verify.Failed},
		{visible + `fn f(v:dyn R,w:dyn R){v==w}`, verify.Failed},
		{visible + `fn f(v:dyn R,w:dyn R){v!=w}`, verify.Failed},
		{visible + `fn f(v:dyn R){v.read();true}`, verify.Failed},
		{visible + `struct Outer{v:dyn R};fn f(x:Outer){x.v.read()==42}`, verify.Failed},
		{visible + `fn f(xs:Array<dyn R>){xs.len()>=0}`, verify.Verified},
		{visible + `fn f(v:dyn R,b:Bool)->Bool requires{!b}{if b{use(v)==42}else{true}}`, verify.Verified},
		{visible + `fn get<T:R>(x:T)->i64{x.read()};fn f(v:dyn R){get(v)==42}`, verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

func TestOpaquePrecondition(t *testing.T) {
	const source = `fn guard(cb:fn(i64)->Bool){cb(0)};fn f(cb:fn(i64)->Bool){true}`
	checkQuery(t, build(t, source, verify.Options{Function: "f", Requires: "guard", Prove: true}), verify.Failed)
}

func TestOpaqueLazyCallRejected(t *testing.T) {
	checked := engine.AnalyzeTypes("lazy.mk", `fn f(cb:fn(lazy i64)->i64){cb(1/0)}`)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	if _, err := verify.Build(checked, verify.Options{Function: "f"}); err == nil || !strings.Contains(err.Error(), "eager parameters") {
		t.Fatal(err)
	}
}
