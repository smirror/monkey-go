package typecheck_test

import "testing"

const multipleContracts = "interface Reader{read(self)->i64}; interface Writer{write(self)->i64}; "
const bothImpls = "struct P{x:i64}; impl P:Reader{read(self){self.x}}; impl P:Writer{write(self){self.x+1}}; "

func TestMultipleGenericConstraints(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{multipleContracts + bothImpls + "fn f<T:Reader + Writer>(x:T)->i64{x.read()+x.write()}; f(P{x:20})", "i64"},
		{multipleContracts + bothImpls + "fn f<T:Reader + Writer>(x:T)->i64{x.read()+x.write()}; fn relay<U:Writer + Reader>(x:U){f(x)}; relay(P{x:20})", "i64"},
		{multipleContracts + bothImpls + "fn f<T:Reader + Writer>(x:T)->i64{x.read()+x.write()}; let g:fn<U:Writer + Reader + Reader>(U)->i64=f; g(P{x:20})", "i64"},
		{multipleContracts + bothImpls + "struct Box<T>{value:T}; method<T:Reader + Writer> Box<T>.total(self)->i64{self.value.read()+self.value.write()}; Box{value:P{x:20}}.total()", "i64"},
		{multipleContracts + bothImpls + "struct Box<T>{value:T}; impl<T:Reader + Writer> Box<T>:Reader{read(self){self.value.read()+self.value.write()}}; fn f<T:Reader>(x:T){x.read()}; f(Box{value:P{x:20}})", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestMultipleConstraintRejections(t *testing.T) {
	reject(t, multipleContracts+"struct P{x:i64}; impl P:Reader{read(self){self.x}}; fn f<T:Reader + Writer>(x:T){x.read()}; f(P{x:1})", "missing explicit impl")
	reject(t, multipleContracts+"fn f<T:Reader + Writer>(x:T){x.read()}; fn g<T:Reader>(x:T){f(x)}", "cannot infer a type satisfying interface Writer")
	reject(t, "interface A{f(self)->i64}; interface B{f(self)->String}; fn f<T:A + B>(x:T)->T{x}", "conflicting interface bounds")
}
