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
		mode         semantic.ArgumentMode
	}{
		{"bound method", "struct P{x:i64}; method P.add(self,x:i64){self.x+x}; let f=P{x:40}.add; let mut n=1; f(n+=1)", semantic.Eager},
		{"stored lazy field", "struct Q{get:fn(lazy i64)->i64}; let f=Q{get:fn(lazy x:i64){x}}.get; let mut n=0; f(n+=1)", semantic.ByName},
		{"local collision", "struct P{x:i64}; method P.f(self,x:i64){x}; struct Q{f:fn(lazy i64)->i64}; let q=Q{f:fn(lazy x:i64){x}}; let mut n=0; q.f(n+=1)", semantic.ByName},
		{"intrinsic collision", "struct Q{get:fn(lazy i64)->i64}; let q=Q{get:fn(lazy x:i64){x}}; let mut n=0; q.get(n+=1)", semantic.ByName},
		{"unknown lazy field", "struct Q{f:fn(lazy i64)->i64}; let q=Q{f:fn(lazy x:i64){x}}; let mut n=0; q.f(n+=1)", semantic.ByName},
		{"unknown eager field", "struct Q{f:fn(i64)->i64}; let q=Q{f:fn(x:i64){x}}; let mut n=0; q.f(n+=1)", semantic.Eager},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertReceiverArgumentFrame(t, tc.source, tc.mode)
		})
	}
}

func assertReceiverArgumentFrame(t *testing.T, source string, mode semantic.ArgumentMode) {
	t.Helper()
	result := engine.AnalyzeTypes("member.mk", source)
	if result.Next == nil || len(result.Diagnostics) != 0 {
		t.Fatalf("diagnostics: %+v", result.Diagnostics)
	}
	a := result.Analysis
	stmts := a.Program.Statements
	call := stmts[len(stmts)-1].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	arg := a.Calls[call].Arguments[0]
	if arg.Mode != mode || result.CallModes[call][0] != mode {
		t.Fatalf("semantic and checked modes disagree: %v, %v", arg.Mode, result.CallModes[call])
	}
	name := call.Arguments[0].(*ast.InfixExpression).Left.(*ast.Identifier)
	ref := a.References[name]
	if mode == semantic.ByName {
		assertDeferredMemberFrame(t, a, arg, ref)
		return
	}
	if arg.Frame != 0 || ref.Access != semantic.GlobalAccess {
		t.Fatal("eager argument retained a candidate frame or capture")
	}
}

func assertDeferredMemberFrame(t *testing.T, a *semantic.Analysis, arg semantic.Argument, ref semantic.Reference) {
	t.Helper()
	frame := a.Frames[arg.Frame]
	if frame == nil || frame.Kind != semantic.DeferredFrame {
		t.Fatal("lazy argument did not retain its actual thunk")
	}
	if !frame.Captures[ref.Binding].ByCell || ref.Access != semantic.CaptureAccess {
		t.Fatal("lazy argument did not capture the mutable cell")
	}
}

func TestReceiverCheckedControlBoundaries(t *testing.T) {
	checkType(t, "struct Q{f:fn(i64)->i64}; let q=Q{f:fn(x:i64){x}}; let f=fn(x:Option<i64>)->Option<i64>{some(q.f(x?))}; f(some(42))", "Option<i64>")
	checkType(t, "struct Q{f:fn(lazy i64)->i64}; let q=Q{f:fn(lazy x:i64){x}}; q.f(if(true){return 42;}else{0})", "i64")
	reject(t, "struct Q{get:fn(lazy i64)->i64}; let q=Q{get:fn(lazy x:i64){x}}; let f=fn(x:Option<i64>)->Option<i64>{some(q.get(x?))}; f(some(42))", "failure propagation requires a function boundary")
	reject(t, "struct Q{get:fn(lazy i64)->i64}; let q=Q{get:fn(lazy x:i64){x}}; outer: while true {q.get(if(true){break outer;}else{0});}", "loop control target is outside")
}
