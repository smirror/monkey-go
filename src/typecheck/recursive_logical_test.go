package typecheck_test

import (
	"testing"

	"monkey-go/src/engine"
)

func TestRecursiveReturnShortCircuit(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"required/and", `fn f(){true && f()};f()`, "Never"},
		{"required/or", `fn g(){false || g()};g()`, "Never"},
		{"required/discarded", `fn f(){true && f();42};f()`, "Never"},
		{"skipped/and", `fn f(){false && f()};f()`, "Bool"},
		{"skipped/or", `fn g(){true || g()};g()`, "Bool"},
		{"conditional/and", `fn f(x:Bool){x && f(x)};f(false)`, "Bool"},
		{"conditional/or", `fn g(x:Bool){x || g(x)};g(true)`, "Bool"},
		{"conditional/named-constant", `const yes=true;fn f(){yes && f()};f()`, "Bool"},
		{"conditional/not-folded", `fn f(){(!true) || f()};f()`, "Bool"},
		{"left-never", `fn f(){f() && false};f()`, "Never"},
		{"skipped/return", `fn f(){false && if true{return 1}else{f()}};f()`, "Bool"},
		{"skipped/nonrecursive", `fn f(){true || if true{return 1}else{false}};f()`, "Bool"},
		{"conditional/return", `fn f(x:Bool){x && if x{return 1}else{f(x);false}};f(false)`, "Union<Bool,i64>"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	const a = `fn a(){true && b()};`
	const b = `fn b(){false || a()};`
	for _, group := range []string{a + b, b + a} {
		checkType(t, group+`a()`, "Never")
		checkType(t, group+`b()`, "Never")
	}
}

func TestRecursiveReturnOperatorDiagnostics(t *testing.T) {
	const b = `fn b(n:i64){b(n);a(n)};`
	for _, expr := range []string{"b(n)+true", "true+b(n)", "b(n)+1", "1+b(n)", "b(n)+b(n)"} {
		a := `fn a(n:i64){if n==0{1}else{` + expr + `}};`
		for _, decls := range []string{a + b, b + a} {
			source := decls + `a(0)`
			if expr != "b(n)+true" && expr != "true+b(n)" {
				checkType(t, source, "i64")
				continue
			}
			checkBoolAdditionError(t, source)
		}
	}
	// The same rule applies without a reconciliation pass.
	checkBoolAdditionError(t, `fn spin(){spin()};spin()+true`)
	checkBoolAdditionError(t, `fn spin(){spin()};true+spin()`)
}

func checkBoolAdditionError(t *testing.T, source string) {
	t.Helper()
	r := engine.AnalyzeTypes("operator.mk", source)
	if r.Next != nil || len(r.Diagnostics) != 1 || r.Diagnostics[0].Message != "operator + is not defined for Bool" || r.Diagnostics[0].Span.Source == nil {
		t.Errorf("%s: expected one invalid Bool operand, got %+v", source, r.Diagnostics)
	}
}

func TestRecursiveReturnSkippedOperandDiagnostics(t *testing.T) {
	for _, source := range []string{`fn f(){false && 1};f()`, `fn f(){true || 1};f()`} {
		r := engine.AnalyzeTypes("logical.mk", source)
		if r.Next != nil || len(r.Diagnostics) != 1 || r.Diagnostics[0].Message != "cannot assign i64 to Bool" {
			t.Errorf("%s: expected one Bool mismatch, got %+v", source, r.Diagnostics)
		}
	}
}
