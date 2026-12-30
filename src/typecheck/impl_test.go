package typecheck_test

import "testing"

func TestIntrinsicImplContracts(t *testing.T) {
	const sized = "interface Sized{len(self)->i64};"
	const size = "fn size<T:Sized>(x:T){x.len()};"
	checkType(t, sized+size+`impl String:Sized{};size("abc")`, "i64")
	checkType(t, sized+`impl [i64]:Sized{};let r:dyn Sized=[1];r`, "dyn Sized")
	reject(t, sized+size+`size("abc")`, "missing explicit impl")
	reject(t, sized+`impl String:Sized{len(self){0}}`, "empty body")
	reject(t, sized+`impl Range:Sized{}`, "no matching intrinsic")
	reject(t, sized+`impl<T> Array<T>:Sized{}`, "concrete receiver")
	reject(t, sized+`impl String:Sized{};impl String:Sized{}`, "duplicate impl")
	reject(t, sized+`impl [i64]:Sized{};impl Tensor<i64,1>:Sized{}`, "duplicate impl")
	reject(t, `interface R{iter(self)->Iterator<String>};impl [i64]:R{}`, "no matching intrinsic")
	reject(t, `interface R{len(self)->Bool};impl String:R{}`, "no matching intrinsic")
	reject(t, `impl String:Unknown{}`, "unknown interface")
	reject(t, `method String.len(self){0}`, "method receiver requires")
}

func TestExplicitImplContracts(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{readable + genericRead + "struct P{x:i64}; method P.read(self){self.x}; impl P: Reader {}; read(P{x:42})", "i64"},
		{"interface Scaler{scale(self, p1: i64)->i64}; struct P{x:i64}; impl P: Scaler {scale(self,n){self.x*n}}; P{x:21}.scale(2)", "i64"},
		{readable + genericRead + pointReader + "interface Other{read(self)->i64}; impl P: Other {}; fn other<T:Other>(x:T){x.read()}; other(P{x:42})", "i64"},
		{readable + genericRead + "struct P{x:i64}; impl P: Reader {read(self){self.x}}; read(P{x:42})", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestExplicitImplRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{readable + genericRead + "struct P{x:i64}; method P.read(self){self.x}; read(P{x:42})", "missing explicit impl"},
		{readable + "struct P{x:i64}; impl P: Reader {}", "missing method read"},
		{readable + "struct P{x:i64}; impl P: Reader {other(self){0}}", "has no method other"},
		{readable + "struct P{x:i64}; impl P: Reader {read(self,n:i64){n}}", "wrong parameter count"},
		{readable + "struct P{x:i64}; impl P: Reader {read(self)->String{\"x\"}}", "expected"},
		{readable + pointReader + "impl P: Reader {}", "duplicate impl"},
		{readable + pointReader + "impl P: Reader {}", "duplicate impl"},
		{"struct P{x:i64}; impl P: Missing {}", "unknown interface constraint"},
		{readable + "impl i64: Reader {}", "impl receiver requires"},
		{readable + "struct P{x:i64}; if(true){impl P: Reader {read(self){self.x}}}", "type declarations must be direct top-level"},
		{readable + genericRead + pointReader + "interface Other{read(self)->i64}; fn other<T:Other>(x:T){x.read()}; other(P{x:42})", "missing explicit impl"},
		{readable + genericRead + "interface Other{read(self)->i64}; fn relay<T:Other>(x:T){read(x)}", "cannot infer a type satisfying interface"},
		{readable + genericRead + "interface Other{read(self)->i64}; let f:fn<T:Other>(T)->i64=read", "cannot assign"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
