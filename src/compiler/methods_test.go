package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"testing"
)

func TestVMUserMethods(t *testing.T){
	for _,source:=range []string{
		`struct P{x:i64}; method P.read(self)->i64{self.x}; P{x:42}.read()`,
		`struct P{x:i64}; method P.add(self,y:i64)->i64{self.x+y}; P{x:20}.add(22)`,
		`let mut n=0; struct P{x:i64}; method P.read(self)->i64{n+=1;self.x+n}; let f=fn(){P{x:40}.read()}; f();f()`,
		`struct P{x:i64}; method P.sum(self,n:i64)->i64{if n==0{self.x}else{1+self.sum(n-1)}};P{x:40}.sum(2)`,
		`struct P{x:i64}; method P.change(mut self)->i64{self.x+=1;self.x};let p=P{x:41};(p.change(),p.x)`,
		`struct Box[T]{value:T}; impl Box { get(self)->T{self.value} };(Box[i64]{value:42}.get(),Box[Bool]{value:true}.get())`,
		`struct P{x:i64}; method P.choose[T](self,x:T)->T{x};P{x:0}.choose[i64](42)`,
	}{
		t.Run(source,func(t *testing.T){assertDestructureParity(t,source)})
	}
}

func TestVMConcreteInterfaceWitnesses(t *testing.T){
	for _,source:=range []string{
		`interface Reader{read(self)->i64}; let f=fn[T:Reader](x:T)->i64{x.read()}; struct P{x:i64}; impl P: Reader {read(self){self.x}}; f(P{x:42})`,
		`interface Reader{read(self)->i64}; struct P{x:i64}; method P.read(self)->i64{self.x}; impl P:Reader{}; fn f[T:Reader](x:T)->i64{x.read()};f(P{x:42})`,
		`interface Reader{read(self)->i64}; fn f[T:Reader](x:T)->i64{x.read()};struct P{x:i64};struct Q{x:i64};impl P:Reader{read(self){self.x}};impl Q:Reader{read(self){self.x+1}};(f(P{x:42}),f(Q{x:41}))`,
		`interface Reader{read(self)->i64}; struct Box[T]{value:T}; impl Box[i64]:Reader{read(self){self.value}};fn f[T:Reader](x:T)->i64{x.read()};f(Box[i64]{value:42})`,
	}{
		t.Run(source,func(t *testing.T){assertDestructureParity(t,source)})
	}
}

func TestVMDynamicInterfaceUnsupported(t *testing.T){
	source:=`interface Reader{read(self)->i64}; struct P{x:i64}; impl P:Reader{read(self){self.x}}; let x:dyn Reader=P{x:42}; x.read()`
	checked:=engine.AnalyzeTypes("method.mk",source)
	if len(checked.Diagnostics)!=0{t.Fatal(checked.Diagnostics)}
	if p,reports:=compiler.Compile(checked);p!=nil||len(reports)==0{t.Fatal("dynamic interface accepted")}
}
