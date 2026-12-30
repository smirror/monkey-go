package vm

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"testing"
)

func TestRuntimeMatchPlans(t *testing.T) {
	for _, source := range []string{
		`enum E{A,B(i64)};match E.B(42){E.A=>0,E.B(x)=>x}`,
		`enum E{A,B(i64)};match E.A{E.A=>42,E.B(x)=>x}`,
		`let v:Option<i64>=Option.Some(42);match v{None=>0,Some(x)=>x}`,
		`let v:Option<i64>=none();match v{Some(x)=>x,None=>42}`,
		`let v:Result<i64,String>=Result.Err("no");match v{Ok(x)=>x,Err(_)=>42}`,
		`let v:Result<i64,String>=Result.Ok(42);match v{Err(_)=>0,Ok(x)=>x}`,
		`struct P{x:i64};let p=P{x:42};match p{P{x:0}=>0,P{x}=>x}`,
		`match (true,42){(false,_)=>0,(true,x) if x>0=>x,_=>0}`,
		`match (){()=>42}`,
	} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("match.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			result := Run(p)
			if len(result.Diagnostics) != 0 {
				t.Fatal(result.Diagnostics)
			}
			if result.Value.Inspect() != "42" {
				t.Fatal(result.Value)
			}
		})
	}
}
