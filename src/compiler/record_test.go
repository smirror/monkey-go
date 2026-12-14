package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"monkey-go/src/object"
	"testing"
)

func TestVMRecordValues(t *testing.T) {
	for _, source := range []string{
		`struct P{x:i64,y:i64}; let p=P{x:20,y:22}; (p.x,p.y)`,
		`struct P{x:i64,y:i64}; let p=P{x:20,y:22}; p.x+p.y`,
		`struct P{x:i64,y:i64}; let mut n=0; let p=P{y:n+=1,x:n+=1}; (p.x,p.y,n)`,
		`struct P{x:i64}; let a=P{x:42}; let mut b=a; b=P{x:0}; (a.x,b.x)`,
		`struct P{x:i64}; P{x:42}==P{x:42}`,
		`struct P{x:i64}; P{x:42}!=P{x:41}`,
		`struct Box[T]{value:T}; Box[i64]{value:42}.value`,
		`struct Box[T]{value:T}; fn wrap[T](x:T)->Box[T]{Box[T]{value:x}}; wrap(42).value`,
		`struct Inner{x:i64}; struct Outer{p:Inner}; Outer{p:Inner{x:42}}.p.x`,
		`struct Node{value:i64,children:Array[Node]}; Node{value:42,children:[]}.value`,
	} {
		t.Run(source,func(t *testing.T){assertDestructureParity(t,source)})
	}
}

func TestVMStructPatterns(t *testing.T) {
	for _, source := range []string{
		`struct P{x:i64,y:i64}; let P{y,x}=P{x:20,y:22}; x+y`,
		`struct P{x:i64,y:i64}; let P{x}=P{x:42,y:0}; x`,
		`struct P{x:i64,y:i64}; let mut P{x,y}=P{x:20,y:22}; x+=1; x+y`,
		`struct P{x:i64}; let (P{x},y)=(P{x:20},22); x+y`,
		`struct Box[T]{value:T}; let Box[i64]{value}=Box[i64]{value:42}; value`,
		`struct P{x:i64,y:i64}; let mut total=0; for P{x,y} in [P{x:20,y:22}]{total+=x+y};total`,
		`struct P{x:i64,y:i64}; let mut total=0; for mut P{x,y} in [P{x:20,y:22}]{x+=1;total+=x+y};total`,
		`struct P{x:i64}; let mut f=fn(){0}; let mut g=fn(){0};for P{x} in [P{x:1},P{x:2}]{if x==1{f=fn(){x}}else{g=fn(){x}}}; (f(),g())`,
	} {
		t.Run(source,func(t *testing.T){assertDestructureParity(t,source)})
	}
}

func TestVMRejectsUnsupportedRecordOperations(t *testing.T) {
	for _, source := range []string{
		`struct P{x:i64}; let mut p=[P{x:42}]; p[0].x=1`,
		`struct P{x:i64}; method P.read(self){self.x}; P{x:42}.read()`,
		`struct P{x:i64}; let P{y}=P{x:42}; y`,
	} {
		p,reports:=compiler.Compile(engine.AnalyzeTypes("record.mk",source))
		if p!=nil || len(reports)==0 {
			t.Fatal("accepted unsupported record operation",source)
		}
	}
}

// Separate analyses allocate different nominal IDs. Compare observable record
// layout and contents instead of treating independently declared types as equal.
func TestVMRecordResult(t *testing.T) {
	source := "struct P{x:i64,y:i64}; P{y:22,x:20}"
	p, reports := compiler.Compile(engine.AnalyzeTypes("record.mk",source))
	if len(reports)!=0 {t.Fatal(reports)}
	got:=vm.Run(p)
	if len(got.Diagnostics)!=0 {t.Fatal(got.Diagnostics)}
	record,ok:=got.Value.(*object.Record)
	if !ok {t.Fatal("expected record",got.Value)}
	if record.Inspect()!="P {x: 20, y: 22}" {t.Fatal(record.Inspect())}
}
