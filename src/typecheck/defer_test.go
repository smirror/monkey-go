package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"testing"
)

func TestDeferredUnitContext(t *testing.T) {
	checkType(t, `fn f() { defer print(1); defer { print(2) } } f()`, "Unit")
	checkType(t, `fn f() { defer { fn g() { return 42; } while true { break; } print(g()) } 7 } f()`, "i64")
	checkType(t, `fn f(x:Option<i64>)->Option<i64> { defer print(x?); some(1) } f(none())`, "Option<i64>")
	checkType(t, `fn f(n:i64) { if n > 0 { defer f(n-1); }; () } f(1)`, "Unit")
	checkType(t, `fn f() { defer f() } f()`, "Unit")
	checkType(t, `fn f() { defer print(if true { return 1; } else { return 2; }); false } f()`, "i64")
	for _, source := range []string{
		`fn f() { let xs = [1]; defer xs.get(0); () }`,
		`fn f() { defer ok(1); () }`,
		`fn f() { defer { err("bad") } () }`,
		`fn f() { defer { 42 } () }`,
		`fn f() { defer f(); 1 }`,
	} {
		t.Run(source, func(t *testing.T) { reject(t, source, "to Unit") })
	}
	reject(t, `fn f() { defer { ok(1); () } }`, "discard Result")
	reject(t, `fn f() { defer { if true { err(1) } } }`, "discard Result")
	checkType(t, `fn f() { defer { let r = ok(1); print(r) } } f()`, "Unit")
	reject(t, `fn f()->i64 { defer print(1) }`, "cannot assign Unit to i64")
}

func TestLowerDeferredCallAndBlock(t *testing.T) {
	checked := engine.AnalyzeTypes("defer.mk", `fn sink<T>(lazy x:T) { print(x) }
		fn outer() { let mut x = 1; defer sink<i64>(x); defer { print(x) } x = 2; () }`)
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err, checked.Diagnostics)
	}
	body := func(p *ast.Program) []ast.Statement {
		return p.Statements[1].(*ast.LetStatement).Value.(*ast.FunctionLiteral).Body.Statements
	}
	for _, i := range []int{1, 2} {
		stmt := body(program)[i].(*ast.ExpressionStatement)
		original := body(checked.Analysis.Program)[i].(*ast.ExpressionStatement)
		if !stmt.Deferred || stmt == original {
			t.Fatal("expected a fresh defer registration")
		}
		if stmt.Span() != original.Span() {
			t.Fatal("lost defer source location")
		}
	}
	checkDeferredLazyCall(t, body(program)[1])
	checkDeferredClosure(t, body(program)[2])
}

func checkDeferredLazyCall(t *testing.T, stmt ast.Statement) {
	t.Helper()
	call := stmt.(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if _, ok := call.Function.(*ast.Identifier); !ok {
		t.Fatal("expected a specialized identifier")
	}
	if call.CheckedSignature == nil || !call.CheckedSignature.Parameters()[0].ByName {
		t.Fatal("lost specialized lazy call")
	}
}

func checkDeferredClosure(t *testing.T, stmt ast.Statement) {
	t.Helper()
	block := stmt.(*ast.ExpressionStatement).Expression.(*ast.CallExpression).Function.(*ast.FunctionLiteral)
	if !block.DeferBody || block.CheckedSignature == nil {
		t.Fatal("lost deferred closure metadata")
	}
	if len(block.LocalCaptures) != 1 || block.LocalCaptures[0].Name != "x" {
		t.Fatal("lost deferred closure capture")
	}
}

func TestLowerDeferredMethod(t *testing.T) {
	checked := engine.AnalyzeTypes("defer.mk", `struct P{x:i64}; method P.show(self) { print(self.x) }
		fn outer(p:P) { let bound = p.show; defer p.show(); defer bound() }`)
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err, checked.Diagnostics)
	}
	body := program.Statements[2].(*ast.LetStatement).Value.(*ast.FunctionLiteral).Body.Statements
	method := body[1].(*ast.ExpressionStatement)
	if !method.Deferred || !body[2].(*ast.ExpressionStatement).Deferred {
		t.Fatal("method expansion lost defer")
	}
	if method.Expression.(*ast.CallExpression).ResolvedMethod == "" {
		t.Fatal("method expansion lost resolved method identity")
	}
}
