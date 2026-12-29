package typecheck_test

import (
	"reflect"
	"slices"
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

func checkedCalls(t *testing.T, source string) *typecheck.Result {
	t.Helper()
	checked := engine.AnalyzeTypes("calls.mk", source)
	if checked.Next == nil {
		t.Fatal(checked.Diagnostics)
	}
	return checked
}

func callAt(a *semantic.Analysis, i int) *ast.CallExpression {
	return a.Program.Statements[i].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
}

func TestNormalizedGenericCalls(t *testing.T) {
	checked := checkedCalls(t, `struct P{x:i64};method P.id<T>(self,x:T)->T{x};let p=P{x:0};
fn id<T>(x:T)->T{x};
id(42);id<i64>(42);
p.id(42);p.id<i64>(42);
let id=fn(x:i64){x+1};id(42)`)
	direct := assertSameTarget(t, checked, 4, semantic.BindingCall)
	method := assertSameTarget(t, checked, 6, semantic.MethodCall)
	shadow := unaryCall(t, checked, 9)
	if direct.Binding == shadow.Binding {
		t.Fatal("shadowed function reused the previous binding")
	}
	a := checked.Analysis
	if method.Binding != a.Declarations[a.Program.Statements[1].(*ast.MethodStatement).Binding] {
		t.Fatal("method lost its declaration identity")
	}
}

func unaryCall(t *testing.T, checked *typecheck.Result, i int) semantic.Call {
	t.Helper()
	n := callAt(checked.Analysis, i)
	call := checked.Analysis.Calls[n]
	if call.Binding == 0 || !types.Equal(call.Result, types.I64) {
		t.Fatalf("%s: missing binding or wrong result: %+v", n, call)
	}
	if call.Signature.Kind() != types.Function || checked.CallSignature(n) != call.Signature {
		t.Fatalf("%s: wrong signature: %+v", n, call)
	}
	if !slices.Equal(call.Arguments, []semantic.Argument{{Mode: semantic.Eager}}) {
		t.Fatalf("%s: wrong arguments: %+v", n, call.Arguments)
	}
	if _, indexed := call.Callee.(*ast.IndexExpression); indexed {
		t.Fatalf("type argument survived as a value: %s", n)
	}
	return call
}

func assertSameTarget(t *testing.T, checked *typecheck.Result, i int, kind semantic.CallKind) semantic.Call {
	t.Helper()
	inferred := unaryCall(t, checked, i)
	explicit := unaryCall(t, checked, i+1)
	if inferred.Kind != kind || explicit.Kind != kind {
		t.Fatalf("expected kind %v, got %v and %v", kind, inferred.Kind, explicit.Kind)
	}
	if inferred.Binding != explicit.Binding || inferred.Callee.String() != explicit.Callee.String() {
		t.Fatalf("different callees: %+v vs %+v", inferred, explicit)
	}
	if !types.Equal(inferred.Signature, explicit.Signature) {
		t.Fatalf("different signatures: %v vs %v", inferred.Signature, explicit.Signature)
	}
	return inferred
}

func TestNormalizedCallOperands(t *testing.T) {
	a := checkedCalls(t, `struct Q{get:fn(lazy i64)->i64};let q=Q{get:fn(lazy n:i64){n+n}};
let mut n=0; q.get(n+=1); [1].get(0)`).Analysis
	field := a.Calls[callAt(a, 3)]
	if field.Kind != semantic.FieldCall || field.Intrinsic != "" {
		t.Fatalf("field treated as intrinsic: %+v", field)
	}
	arg := field.Arguments[0]
	id := a.Declarations[a.Program.Statements[2].(*ast.LetStatement).Name]
	if arg.Mode != semantic.ByName || !a.Frames[arg.Frame].Captures[id].ByCell {
		t.Fatalf("lost by-name field capture: %+v", field)
	}
	intrinsic := a.Calls[callAt(a, 4)]
	if intrinsic.Kind != semantic.IntrinsicCall || intrinsic.Intrinsic == "" {
		t.Fatalf("missing intrinsic: %+v", intrinsic)
	}
	if intrinsic.Arguments[0].Mode != semantic.Eager {
		t.Fatalf("lost eager intrinsic: %+v", intrinsic)
	}
}

func TestValueIndexIsNotTypeApplication(t *testing.T) {
	a := checkedCalls(t, `(fn(x:i64){x},0)[0](42)`).Analysis
	n := callAt(a, 0)
	indexed := a.Calls[n]
	if indexed.Kind != semantic.ValueCall || indexed.Binding != 0 {
		t.Fatalf("value subscript treated as named call: %+v", indexed)
	}
	if indexed.Callee != n.Function {
		t.Fatalf("erased a value subscript: %+v", indexed)
	}
}

func TestNormalizedCallMacroOrigin(t *testing.T) {
	calls := checkedCalls(t, `fn id<T>(x:T)->T{x};
macro inner(x){id<i64>(x)};
macro outer(x){inner(x)};
outer(42);id(1)`).Analysis.Calls
	if len(calls) != 2 {
		t.Fatalf("expected only executable calls: %v", calls)
	}
	got := make(map[int][]string)
	for n, call := range calls {
		if call.Kind != semantic.BindingCall || n.Span().Source.Name != "calls.mk" {
			t.Fatalf("%s: %+v", n, call)
		}
		got[n.Span().Start.Line] = expansionNames(call.Origin)
	}
	want := map[int][]string{2: {"inner", "outer"}, 4: nil}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expansion history by line: got %v, want %v", got, want)
	}
}

func expansionNames(origin *semantic.MacroOrigin) []string {
	var names []string
	for ; origin != nil; origin = origin.Parent {
		names = append(names, origin.Expansion.Call.Function.String())
	}
	return names
}

func TestRejectedCallNotPublished(t *testing.T) {
	bad := engine.AnalyzeTypes("bad.mk", `fn id(x:i64){x};id(true)`)
	if bad.Next != nil || len(bad.Analysis.Calls) != 1 {
		t.Fatal(bad.Diagnostics)
	}
	call := bad.Analysis.Calls[callAt(bad.Analysis, 1)]
	if call.Kind != semantic.UncheckedCall || call.Callee != nil {
		t.Fatalf("rejected call published: %+v", call)
	}
}

func TestNormalizeOnlyFinalCalls(t *testing.T) {
	// Selecting a method as a value generates a forwarding closure. It is
	// the call in the rechecked tree, not the original field, that must bind.
	a := checkedCalls(t, `struct P{x:i64};method P.id<T>(self,x:T)->T{x};let f=P{x:1}.id;f(42)`).Analysis
	if len(a.MethodCalls) != 1 {
		t.Fatalf("expected one forwarding call: %v", a.MethodCalls)
	}
	for n, id := range a.MethodCalls {
		call := a.Calls[n]
		if call.Kind != semantic.MethodCall || call.Binding != id {
			t.Fatalf("missing forwarding operation: %+v", call)
		}
		if call.Field() == nil {
			t.Fatal("forwarding operation lost its receiver")
		}
	}
}

func TestNormalizedImportedMethod(t *testing.T) {
	s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: associatedModuleSources{
		"lib.mk": `struct P{x:i64};method P.id<T>(self,x:T)->T{x};let p=P{x:0};{"P":P,"p":p}`,
	}})
	checked := s.Analyze("calls.mk", `let lib=import("lib.mk");lib.p.id<i64>(42)`)
	if checked.Next == nil {
		t.Fatal(checked.Diagnostics)
	}
	a := checked.Analysis
	n := callAt(a, 1)
	call := a.Calls[n]
	if call.Kind != semantic.ImportedMethodCall || call.Binding != 0 {
		t.Fatalf("foreign method treated as local: %+v", call)
	}
	if a.ImportedMethodCalls[n].Signature == nil || call.Field() == nil {
		t.Fatalf("lost imported method metadata: %+v", call)
	}
}
