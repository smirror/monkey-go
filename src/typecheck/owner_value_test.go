package typecheck_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"strings"
	"testing"
)

func TestAssociatedOwnerLowering(t *testing.T) {
	const decl = `struct Box<T>{x:T};impl Box{const EMPTY:Array<T>=[];a()->i64{Box<T>.EMPTY.len()} f<U>(x:U)->U{x} get(x:T)->T{x} rec(n:i64)->i64{if n==0{0}else{Box<T>.rec(n-1)}} };`
	for _, source := range []string{
		`Box<i64>.a()`, `Box<i64>.f(42)`, `Box.get(true)`, `Box<Bool>.rec(3)`,
		`let f=Box<i64>.f;f<Bool>(true)`, `const xs=Box<Bool>.EMPTY;xs`,
		`impl Box{again(x:T,n:i64)->T{if n==0{x}else{Box.again(x,n-1)}}};Box.again(3,2)`,
	} {
		checked := engine.AnalyzeTypes("owner.mk", decl+source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(source, checked.Diagnostics)
		}
		if _, err := typecheck.LowerInterpreter(checked); err != nil {
			t.Fatal(err)
		}
	}
	for source, want := range map[string]string{
		`Box.a()`: "explicit owner", `Box.EMPTY`: "explicit owner", `Box.f(42)`: "explicit owner",
		`impl Box{wrong()->i64{Box<Bool>.wrong()}}`: "preserve owner",
		`impl Box{wrong()->i64{Box.wrong()}}`:       "explicit owner",
		`Box<Bool,i64>.f(1)`:                        "invalid type arguments",
	} {
		checked := engine.AnalyzeTypes("owner.mk", decl+source)
		if len(checked.Diagnostics) == 0 || !strings.Contains(checked.Diagnostics[0].Message, want) {
			t.Fatal(source, checked.Diagnostics)
		}
	}
}

func TestTypedSelfInAssociatedFunctions(t *testing.T) {
	const src = `struct Box<T> { value: T }
impl Box {
    get(self: Box<T>) -> T { self.value }
    fn set(mut self: Box<T>, v: T) -> T { self.value = v; self.value }
    read(self) -> T { self.value }
    from(box: Box<T>) -> T { box.value }
    other(x: T, self: Box<T>) -> T { x }
}
fn ordinary(self: i64) { self }
let b = Box<i64>{value: 1}
Box.set(b, Box.get(b)) + b.read()`
	result := engine.AnalyzeTypes("box.mk", src)
	if len(result.Diagnostics) != 0 || result.Next == nil {
		t.Fatalf("expected valid calls, got %+v", result.Diagnostics)
	}
	if len(result.Warnings) != 2 {
		t.Fatalf("expected two typed self warnings, got %+v", result.Warnings)
	}
	check := func(i, column int, name, receiver string) {
		t.Helper()
		w := result.Warnings[i]
		if w.Span.Start.Line != i+3 || w.Span.Start.Column != column {
			t.Fatalf("expected warning on self in %s, got %+v", name, w)
		}
		for _, text := range []string{"Box." + name, "parameter and its uses", "'" + receiver + "' without", "value." + name + "(...)"} {
			if !strings.Contains(w.Message, text) {
				t.Errorf("expected %q in %q", text, w.Message)
			}
		}
	}
	check(0, 9, "get", "self")
	check(1, 16, "set", "mut self")
}
