package vmrepl

import (
	"bytes"
	"monkey-go/src/bytecode"
	"monkey-go/src/vm"
	"strings"
	"testing"
)

func want(t *testing.T, s *Session, source, expected string) {
	t.Helper()
	result := s.Execute("repl.mk", source)
	if len(result.Diagnostics) != 0 {
		t.Fatal(source, result.Diagnostics)
	}
	if result.Value == nil || result.Value.Inspect() != expected {
		t.Fatal(source, result.Value, expected)
	}
}

func fail(t *testing.T, s *Session, source, expected string) {
	t.Helper()
	result := s.Execute("repl.mk", source)
	if result.Value != nil || len(result.Diagnostics) == 0 {
		t.Fatal("expected error", source, result)
	}
	for _, d := range result.Diagnostics {
		if strings.Contains(d.Message, expected) {
			return
		}
	}
	t.Fatal(source, result.Diagnostics)
}

func TestPersistentVMClosuresAndShadowing(t *testing.T) {
	s := NewSession(vm.Options{})
	want(t, s, "let mut n=40", "40")
	want(t, s, "let read=fn()->i64{n}", "fn(){\nn\n}")
	want(t, s, "n+=2", "42")
	want(t, s, "read()", "42")
	want(t, s, `let n="shadow"`, "shadow")
	want(t, s, "read()", "42")
	want(t, s, "let make=fn(x:i64)->fn(i64)->i64{fn(y:i64){x+y}}", "fn(x){\nfn(y)(x + y)\n}")
	want(t, s, "let f=make(40)", "fn(y){\n(x + y)\n}")
	want(t, s, "f(2)", "42")
}

func TestPersistentVMGenericSpecialization(t *testing.T) {
	s := NewSession(vm.Options{})
	want(t, s, "fn id<T>(x:T)->T{x}", "fn(x){\nx\n}")
	want(t, s, "id(42)", "42")
	want(t, s, "id(true)", "true")
	want(t, s, "id(7)", "7")
	want(t, s, "let f:fn(i64)->i64=id", "fn(x){\nx\n}")
	want(t, s, "f(42)", "42")
}

func oversizedMatrix() string {
	return "[" + strings.Repeat("1,", bytecode.MaxStack) + "1;]"
}

func TestPersistentVMNoReplayAndFailures(t *testing.T) {
	var out bytes.Buffer
	s := NewSession(vm.Options{Stdout: &out})
	want(t, s, "let mut n=1;print(n);n", "1")
	fail(t, s, "n=9;print(n);let wrong:i64=true", "cannot assign")
	fail(t, s, "n=9;print(n);"+oversizedMatrix(), "oversized matrix")
	want(t, s, "n", "1")
	fail(t, s, "n=2;print(n);let installed=42;1/0;let missing=3", "division by zero")
	want(t, s, "installed+n", "44")
	fail(t, s, "missing", "identifier not found")
	want(t, s, "n", "2")
	if out.String() != "1\n2\n" {
		t.Fatal("earlier output replayed", out.String())
	}
}

func TestPersistentVMNestedFailureRestoresRoot(t *testing.T) {
	s := NewSession(vm.Options{})
	want(t, s, "let mut n=1;fn bad()->i64{n=2;1/0};n", "1")
	fail(t, s, "bad()", "division by zero")
	want(t, s, "n", "2")
	want(t, s, "n+=40", "42")
}

func TestPersistentVMIteratorAndMacro(t *testing.T) {
	s := NewSession(vm.Options{})
	want(t, s, "let mut n=0;let it=[1,2].iter().map(fn(x){n+=1;x});n", "0")
	want(t, s, "it.collect()", "[1, 2]")
	want(t, s, "it.collect()", "[1, 2]")
	want(t, s, "n", "4")
	want(t, s, "let twice=macro(x){x+x}; ()", "()")
	want(t, s, "twice(21)", "42")
	fail(t, s, "let twice=macro(x){0}; "+oversizedMatrix(), "oversized matrix")
	want(t, s, "twice(21)", "42")
}

func TestPersistentVMPartialDeclarations(t *testing.T) {
	s := NewSession(vm.Options{})
	want(t, s, "let x=42", "42")
	want(t, s, `return 1;let x="skipped"`, "1")
	want(t, s, "x", "42")
	want(t, s, "let flag=true; if flag{let actual=42}else{let actual=0}; ()", "()")
	want(t, s, "actual", "42")
}
