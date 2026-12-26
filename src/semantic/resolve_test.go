package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/evaluator"
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/parser"
	"monkey-go/src/semantic"
	"strings"
	"testing"
)

func analyze(t *testing.T, source string, previous *semantic.State) *semantic.Analysis {
	t.Helper()
	p := parser.New(lexer.NewWithFilename("semantic.mk", source))
	program := p.ParseProgram()
	if len(p.Diagnostics()) != 0 {
		t.Fatalf("syntax diagnostics: %+v", p.Diagnostics())
	}
	macros := object.NewEnvironment()
	evaluator.DefineMacros(program, macros)
	expanded, err := evaluator.ExpandMacros(program, macros)
	if err != nil {
		t.Fatal(err)
	}
	if previous == nil {
		previous = semantic.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
	}
	return semantic.Resolve(expanded.(*ast.Program), previous)
}

func accepted(t *testing.T, source string, previous *semantic.State) *semantic.Analysis {
	t.Helper()
	result := analyze(t, source, previous)
	if len(result.Diagnostics) != 0 || result.Next == nil {
		t.Fatalf("unexpected semantic diagnostics: %+v", result.Diagnostics)
	}
	return result
}

func declarationAt(t *testing.T, result *semantic.Analysis, index int) semantic.Binding {
	t.Helper()
	stmt := result.Program.Statements[index].(*ast.LetStatement)
	id := result.Declarations[stmt.Name]
	binding, ok := result.Bindings[id]
	if !ok {
		t.Fatalf("missing binding for %s", stmt.Name.Value)
	}
	return binding
}

func functionAt(result *semantic.Analysis, index int) *ast.FunctionLiteral {
	return result.Program.Statements[index].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
}

func expressionAt(result *semantic.Analysis, index int) ast.Expression {
	return result.Program.Statements[index].(*ast.ExpressionStatement).Expression
}

func assertReference(t *testing.T, result *semantic.Analysis, node *ast.Identifier, want semantic.Reference) {
	t.Helper()
	ref, ok := result.References[node]
	if !ok || ref != want {
		t.Fatalf("incorrect reference: %+v, want %+v", ref, want)
	}
}

func assertCapture(t *testing.T, frame *semantic.Frame, want semantic.Capture) {
	t.Helper()
	got, ok := frame.Captures[want.Binding]
	if !ok || got != want {
		t.Fatalf("capture %+v, want %+v", got, want)
	}
}

func TestShadowingAndStableCapture(t *testing.T) {
	result := accepted(t, "let x = 1; let read = fn() { x }; let x = 2; x", nil)
	old, fresh := declarationAt(t, result, 0), declarationAt(t, result, 2)
	if old.ID == fresh.ID || old.Slot == fresh.Slot {
		t.Fatal("shadowing reused a binding or slot")
	}
	fn := functionAt(result, 1)
	read := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.Identifier)
	assertReference(t, result, read, semantic.Reference{Binding: old.ID, Access: semantic.CaptureAccess})
	assertReference(t, result, expressionAt(result, 3).(*ast.Identifier), semantic.Reference{Binding: fresh.ID, Access: semantic.GlobalAccess})
	assertCapture(t, result.Frames[result.Functions[fn]], semantic.Capture{Binding: old.ID, ByCell: false})
}

func TestTransitiveMutableCapture(t *testing.T) {
	result := accepted(t, "let mut n = 0; let make = fn() { fn() { n += 1 } }; make()", nil)
	n := declarationAt(t, result, 0)
	outer := functionAt(result, 1)
	inner := outer.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	assertCapture(t, result.Frames[result.Functions[outer]], semantic.Capture{Binding: n.ID, ByCell: true})
	assertCapture(t, result.Frames[result.Functions[inner]], semantic.Capture{Binding: n.ID, ByCell: true})
	update := inner.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	name := update.Left.(*ast.Identifier)
	if result.References[name].Use != semantic.ReadWrite {
		t.Fatal("compound update lost its read/write use")
	}
}

func TestRecursiveFunctionBinding(t *testing.T) {
	result := accepted(t, "let f = fn(n) { if (n == 0) { 0 } else { f(n - 1) } }; f(3)", nil)
	f := declarationAt(t, result, 0)
	fn := functionAt(result, 0)
	if !f.Recursive {
		t.Fatal("named function needs a recursive cell")
	}
	assertCapture(t, result.Frames[result.Functions[fn]], semantic.Capture{Binding: f.ID, ByCell: true})
	param := result.Bindings[result.Declarations[fn.Parameters[0]]]
	if param.Kind != semantic.ParameterBinding || param.Frame != result.Functions[fn] {
		t.Fatal("incorrect parameter slot")
	}
}

func TestPersistentStateAndFailureIsolation(t *testing.T) {
	first := accepted(t, "let mut x = 1; let read = fn() { x }", nil)
	old, _ := first.Next.Lookup("x")
	failed := analyze(t, "let x = 2; missing", first.Next)
	if failed.Next != nil || len(failed.Diagnostics) == 0 {
		t.Fatal("failed submission produced a new state")
	}
	second := accepted(t, "x += 1; let x = 9; read()", first.Next)
	fresh, _ := second.Next.Lookup("x")
	unchanged, _ := first.Next.Lookup("x")
	if unchanged.ID != old.ID || fresh.ID == old.ID {
		t.Fatal("state snapshots changed previous bindings")
	}
	ref := expressionAt(second, 0).(*ast.InfixExpression).Left.(*ast.Identifier)
	assertReference(t, second, ref, semantic.Reference{Binding: old.ID, Access: semantic.GlobalAccess, Use: semantic.ReadWrite})
}

func TestBuiltinsAndModuleClassification(t *testing.T) {
	state := semantic.NewState(semantic.Options{
		Builtins:  evaluator.BuiltinNames(),
		Externals: []semantic.External{{Name: "external", Module: true}},
	})
	result := accepted(t, "let math = import(\"math.mk\"); external; math; let len = 3; len", state)
	math := declarationAt(t, result, 0)
	if math.Kind != semantic.ModuleBinding {
		t.Fatal("module namespace not identified")
	}
	external, _ := state.Lookup("external")
	assertReference(t, result, expressionAt(result, 1).(*ast.Identifier), semantic.Reference{Binding: external.ID, Access: semantic.ModuleAccess})
	assertReference(t, result, expressionAt(result, 2).(*ast.Identifier), semantic.Reference{Binding: math.ID, Access: semantic.ModuleAccess})
	assertReference(t, result, expressionAt(result, 4).(*ast.Identifier), semantic.Reference{Binding: declarationAt(t, result, 3).ID, Access: semantic.GlobalAccess})
	builtin, ok := state.Lookup("range")
	if !ok || builtin.Kind != semantic.BuiltinBinding {
		t.Fatal("registered constructor builtin missing")
	}
	if _, ok := state.Lookup("map"); ok {
		t.Fatal("method leaked into global builtin namespace")
	}
}

func assertDiagnostic(t *testing.T, source, message string) {
	t.Helper()
	result := analyze(t, source, nil)
	if result.Next != nil {
		t.Fatal("invalid program produced a committed state")
	}
	for _, report := range result.Diagnostics {
		if strings.Contains(report.Message, message) && report.Kind == semantic.DiagnosticKind {
			if report.Span.Source == nil || report.Span.Source.Name != "semantic.mk" {
				t.Fatal("semantic diagnostic lost source")
			}
			return
		}
	}
	t.Fatalf("expected %q, got %+v", message, result.Diagnostics)
}

func TestNameAndMutationDiagnostics(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let x = missing", "identifier not found: missing"},
		{"let x = 1; x = 2", "cannot assign to immutable binding: x"},
		{"let f = fn() { x }; let x = 2; f()", "identifier not found: x"},
		{"let x = 1; [x][0] += 2", "left side of assignment must be an identifier"},
		{"for i in [1] {} i", "identifier not found: i"},
		{"fn(lazy x) { 42 }(missing)", "identifier not found: missing"},
		{"len = 1", "identifier not found: len"},
		{"print = 1", "cannot assign to immutable binding: print"},
		{"let m = macro() { missing }; m()", "identifier not found: missing"},
	} {
		t.Run(tc.source, func(t *testing.T) { assertDiagnostic(t, tc.source, tc.message) })
	}
}

func TestReadOnlyAnalysisDoesNotExposeSnapshot(t *testing.T) {
	first := accepted(t, "let x = 42", nil)
	read := accepted(t, "x", first.Next)
	clear(read.Bindings)
	fork := accepted(t, "let y = x", read.Next)
	if _, ok := fork.Next.Lookup("y"); !ok {
		t.Fatal("missing new binding")
	}
	if _, ok := read.Next.Lookup("y"); ok {
		t.Fatal("declaration leaked to previous snapshot")
	}
	if _, ok := read.Next.Lookup("x"); !ok {
		t.Fatal("analysis exposed internal bindings")
	}
}

func TestContractScope(t *testing.T) {
	accepted(t, "fn f(x:i64)->i64 requires{x>0}{x}", nil)
	accepted(t, "fn f(x:i64)->i64 requires{x>0} ensures(r){r==x}{x}", nil)
	for _, tc := range []struct{ src, message string }{
		{"fn f(x:i64)->i64 requires{r==x} ensures(r){true}{x}", "identifier not found: r"},
		{"fn f(x:i64)->i64 ensures(r){true}{r}", "identifier not found: r"},
		{"let r=1; fn f(x:i64)->i64 requires{x==r} ensures(r){true}{x}", "outside its parameters"},
		{"let r=true; fn f(x:i64)->i64 ensures(v){true && r}{x}", "outside its parameters"},
		{"fn g(){fn f(x:i64)->i64 requires{true}{x}; f(1)}", "top-level"},
	} {
		assertDiagnostic(t, tc.src, tc.message)
	}
}
