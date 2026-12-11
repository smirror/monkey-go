package typecheck_test

import (
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/semantic"
)

func TestReceiverCheckedArgumentFrames(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		mode semantic.ArgumentMode
	}{
		{"local collision", "struct P{x:i64}; method P.f(self,x:i64){x}; struct Q{f:fn(lazy i64)->i64}; let q=new Q{f:fn(lazy x:i64){x}}; let mut n=0; q.f(n+=1)", semantic.ByName},
		{"intrinsic collision", "struct Q{get:fn(lazy i64)->i64}; let q=new Q{get:fn(lazy x:i64){x}}; let mut n=0; q.get(n+=1)", semantic.ByName},
		{"unknown lazy field", "struct Q{f:fn(lazy i64)->i64}; let q=new Q{f:fn(lazy x:i64){x}}; let mut n=0; q.f(n+=1)", semantic.ByName},
		{"unknown eager field", "struct Q{f:fn(i64)->i64}; let q=new Q{f:fn(x:i64){x}}; let mut n=0; q.f(n+=1)", semantic.Eager},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := engine.AnalyzeTypes("member.mk", tc.source)
			if result.Next == nil || len(result.Diagnostics) != 0 {
				t.Fatalf("diagnostics: %+v", result.Diagnostics)
			}
			a := result.Analysis
			stmts := a.Program.Statements
			call := stmts[len(stmts)-1].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
			arg := a.Calls[call].Arguments[0]
			if arg.Mode != tc.mode || result.CallModes[call][0] != tc.mode {
				t.Fatalf("semantic and checked modes disagree: %v, %v", arg.Mode, result.CallModes[call])
			}
			name := call.Arguments[0].(*ast.InfixExpression).Left.(*ast.Identifier)
			ref := a.References[name]
			if tc.mode == semantic.ByName {
				frame := a.Frames[arg.Frame]
				if frame == nil || frame.Kind != semantic.DeferredFrame || !frame.Captures[ref.Binding].ByCell || ref.Access != semantic.CaptureAccess {
					t.Fatal("lazy argument did not retain its actual thunk and captured cell")
				}
			} else if arg.Frame != 0 || ref.Access != semantic.GlobalAccess {
				t.Fatal("eager argument retained a candidate frame or capture")
			}
		})
	}
}

func TestReceiverCheckedControlBoundaries(t *testing.T) {
	checkType(t, "struct Q{f:fn(i64)->i64}; let q=new Q{f:fn(x:i64){x}}; let f=fn(x:Option[i64])->Option[i64]{some(q.f(x?))}; f(some(42))", "Option[i64]")
	checkType(t, "struct Q{f:fn(lazy i64)->i64}; let q=new Q{f:fn(lazy x:i64){x}}; q.f(if(true){return 42;}else{0})", "i64")
	reject(t, "struct Q{get:fn(lazy i64)->i64}; let q=new Q{get:fn(lazy x:i64){x}}; let f=fn(x:Option[i64])->Option[i64]{some(q.get(x?))}; f(some(42))", "failure propagation requires a function boundary")
	reject(t, "struct Q{get:fn(lazy i64)->i64}; let q=new Q{get:fn(lazy x:i64){x}}; outer: while true {q.get(if(true){break outer;}else{0});}", "loop control target is outside")
}
