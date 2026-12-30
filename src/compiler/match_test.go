package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestVMEnumMatchParity(t *testing.T) {
	for _, source := range []string{
		`enum E{Idle,Pair(i64,i64)}; match E.Pair(20,22){E.Idle=>0,E.Pair(a,b)=>a+b}`,
		`enum E{Idle,Pair(i64,i64)}; match E.Idle{E.Idle=>42,E.Pair(a,b)=>a+b}`,
		`enum E{Idle,Pair(i64,i64)}; let mut n=0;fn next(){n+=1;n};match E.Pair(next(),next()){E.Idle=>0,E.Pair(a,b)=>a*10+b+n}`,
		`enum E{A(i64)};enum F{A(i64)};E.A(42)==F.A(42)`,
		`enum E{A(i64)};E.A(42)==E.A(42)`,
		`enum E<T>{Empty,Value(T)};fn wrap<T>(x:T)->E<T>{E<T>.Value(x)};match wrap(42){E<i64>.Empty=>0,E<i64>.Value(x)=>x}`,
		`enum E{Idle,Pair(i64,i64)};match some(E.Pair(20,22)){None=>0,Some(E.Idle)=>0,Some(E.Pair(a,b))=>a+b}`,
		`let v:Option<i64>=Option.Some(42);match v{None=>0,Some(x)=>x}`,
		`let v:Result<i64,String>=Result.Err("no");match v{Ok(x)=>x,Err(_)=>42}`,
	} {
		t.Run(source, func(t *testing.T) { assertDestructureParity(t, source) })
	}
}

func TestVMMatchPatternsAndGuards(t *testing.T) {
	for _, source := range []string{
		`let mut n=0;fn next(){n+=1;42};let value=match next(){0=>0,x if x<0=>1,x=>x};(value,n)`,
		`let mut n=0;match 42{0 if (n+=1)==1=>0,x if (n+=1)==2=>0,x=>x+n}`,
		`match (true,42){(false,_)=>0,(true,x)=>x}`,
		`match -42{-42=>42,_=>0}`,
		`match "hello"{"hello"=>42,_=>0}`,
		`match (){()=>42}`,
		`struct P{x:i64,y:i64};let p=P{x:20,y:22};match p{P{x:0}=>0,P{x,y}=>x+y}`,
		`let f=match (20,22){(a,b)=>fn(){a+b}};f()`,
		`fn f(x:i64)->i64{match x{0=>{return 42},_=>x};0};f(0)`,
		`let mut sum=0;for x in [1,2,3]{match x{1=>{continue},3=>{break},_=>{sum+=x;()}}};sum`,
	} {
		t.Run(source, func(t *testing.T) { assertDestructureParity(t, source) })
	}
}

func TestVMEnumResult(t *testing.T) {
	source := `enum E{Pair(i64,i64)};E.Pair(20,22)`
	p, reports := compiler.Compile(engine.AnalyzeTypes("match.mk", source))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	got := vm.Run(p)
	if len(got.Diagnostics) != 0 || got.Value.Inspect() != "E.Pair(20, 22)" {
		t.Fatal(got)
	}
}

func TestVMRejectsNonExhaustiveMatch(t *testing.T) {
	for _, source := range []string{
		`enum E{A,B};match E.A{E.A=>1}`,
		`let v:Option<i64>=some(1);match v{Some(x) if x>0=>x,None=>0}`,
	} {
		if p, reports := compiler.Compile(engine.AnalyzeTypes("match.mk", source)); p != nil || len(reports) == 0 {
			t.Fatal("accepted non-exhaustive match", source)
		}
	}
}
