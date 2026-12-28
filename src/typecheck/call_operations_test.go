package typecheck_test

import (
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func TestNormalizedGenericCalls(t *testing.T) {
	checked := engine.AnalyzeTypes("calls.mk", `struct P{x:i64};method P.id<T>(self,x:T)->T{x};let p=P{x:0};
fn id<T>(x:T)->T{x};
id(42);id<i64>(42);
p.id(42);p.id<i64>(42);
let id=fn(x:i64){x+1};id(42)`)
	if checked.Next == nil {
		t.Fatal(checked.Diagnostics)
	}
	a := checked.Analysis
	at := func(i int) semantic.Call {
		t.Helper()
		n := a.Program.Statements[i].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		call := a.Calls[n]
		if call.Binding == 0 || !types.Equal(call.Result, types.I64) || call.Signature.Kind() != types.Function || checked.CallSignature(n) != call.Signature ||
			len(call.Arguments) != 1 || call.Arguments[0] != (semantic.Argument{Mode: semantic.Eager}) {
			t.Fatalf("%s: %+v", n, call)
		}
		if _, indexed := call.Callee.(*ast.IndexExpression); indexed {
			t.Fatalf("type argument survived as a value: %s", n)
		}
		return call
	}
	for i, kind := range map[int]semantic.CallKind{4: semantic.BindingCall, 6: semantic.MethodCall} {
		inferred, explicit := at(i), at(i+1)
		if inferred.Kind != kind || explicit.Kind != kind || inferred.Binding != explicit.Binding ||
			!types.Equal(inferred.Signature, explicit.Signature) || inferred.Callee.String() != explicit.Callee.String() {
			t.Fatalf("different operations: %+v vs %+v", inferred, explicit)
		}
	}
	if at(4).Binding == at(9).Binding || at(6).Binding != a.Declarations[a.Program.Statements[1].(*ast.MethodStatement).Binding] {
		t.Fatal("lost lexical identity")
	}
}

func TestNormalizedCallOperands(t *testing.T) {
	checked := engine.AnalyzeTypes("calls.mk", `struct Q{get:fn(lazy i64)->i64};let q=Q{get:fn(lazy n:i64){n+n}};
let mut n=0; q.get(n+=1); [1].get(0); (fn(x:i64){x},0)[0](42)`)
	if checked.Next == nil {
		t.Fatal(checked.Diagnostics)
	}
	a := checked.Analysis
	at := func(i int) *ast.CallExpression {
		return a.Program.Statements[i].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	}
	field, intrinsic, indexed := a.Calls[at(3)], a.Calls[at(4)], a.Calls[at(5)]
	arg := field.Arguments[0]
	id := a.Declarations[a.Program.Statements[2].(*ast.LetStatement).Name]
	if field.Kind != semantic.FieldCall || field.Intrinsic != "" || arg.Mode != semantic.ByName || !a.Frames[arg.Frame].Captures[id].ByCell {
		t.Fatalf("lost by-name field capture: %+v", field)
	}
	if intrinsic.Kind != semantic.IntrinsicCall || intrinsic.Intrinsic == "" || intrinsic.Arguments[0].Mode != semantic.Eager {
		t.Fatalf("lost eager intrinsic: %+v", intrinsic)
	}
	if indexed.Kind != semantic.ValueCall || indexed.Callee != at(5).Function || indexed.Binding != 0 {
		t.Fatalf("erased a value subscript: %+v", indexed)
	}
}

func TestNormalizedCallMacroOrigin(t *testing.T) {
	checked := engine.AnalyzeTypes("calls.mk", `fn id<T>(x:T)->T{x};
macro inner(x){id<i64>(x)};
macro outer(x){inner(x)};
outer(42);id(1)`)
	if checked.Next == nil {
		t.Fatal(checked.Diagnostics)
	}
	calls := checked.Analysis.Calls
	if len(calls) != 2 {
		t.Fatalf("expected only executable calls: %v", calls)
	}
	for n, call := range calls {
		if call.Kind != semantic.BindingCall || n.Span().Source.Name != "calls.mk" {
			t.Fatalf("%s: %+v", n, call)
		}
		switch n.Span().Start.Line {
		case 2:
			origin := call.Origin
			for _, name := range []string{"inner", "outer"} {
				if origin == nil || origin.Expansion.Call.Function.String() != name {
					t.Fatalf("missing %s origin: %+v", name, origin)
				}
				origin = origin.Parent
			}
			if origin != nil {
				t.Fatal("extra macro origin")
			}
		case 4:
			if call.Origin != nil {
				t.Fatal("macro origin escaped expansion")
			}
		default:
			t.Fatal(n.Span())
		}
	}
}

func TestNormalizeOnlyFinalCalls(t *testing.T) {
	bad := engine.AnalyzeTypes("bad.mk", `fn id(x:i64){x};id(true)`)
	if bad.Next != nil || len(bad.Analysis.Calls) != 1 {
		t.Fatal(bad.Diagnostics)
	}
	for _, call := range bad.Analysis.Calls {
		if call.Kind != semantic.UncheckedCall || call.Callee != nil {
			t.Fatalf("rejected call published: %+v", call)
		}
	}
	// Selecting a method as a value generates a forwarding closure. It is
	// the call in the rechecked tree, not the original field, that must bind.
	checked := engine.AnalyzeTypes("bound.mk", `struct P{x:i64};method P.id<T>(self,x:T)->T{x};let f=P{x:1}.id;f(42)`)
	if checked.Next == nil || len(checked.Analysis.MethodCalls) != 1 {
		t.Fatal(checked.Diagnostics)
	}
	for n, id := range checked.Analysis.MethodCalls {
		call := checked.Analysis.Calls[n]
		if call.Kind != semantic.MethodCall || call.Binding != id || call.Field() == nil {
			t.Fatalf("missing forwarding operation: %+v", call)
		}
	}
}
