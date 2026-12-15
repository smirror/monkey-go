package typecheck_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"strings"
	"testing"
)

func TestAssociatedOwnerLowering(t *testing.T) {
	const decl = `struct Box[T]{x:T};impl Box{const EMPTY:Array[T]=[];a()->i64{Box[T].EMPTY.len()} f[U](x:U)->U{x} get(x:T)->T{x} rec(n:i64)->i64{if n==0{0}else{Box[T].rec(n-1)}} };`
	for _, source := range []string{
		`Box[i64].a()`, `Box[i64].f(42)`, `Box.get(true)`, `Box[Bool].rec(3)`,
		`let f=Box[i64].f;f[Bool](true)`, `alias B=Box[Bool];const xs=B.EMPTY;xs`,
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
		`impl Box{wrong()->i64{Box[Bool].wrong()}}`: "preserve owner",
		`impl Box{wrong()->i64{Box.wrong()}}`:       "explicit owner",
		`Box[Bool,i64].f(1)`:                        "invalid type arguments",
	} {
		checked := engine.AnalyzeTypes("owner.mk", decl+source)
		if len(checked.Diagnostics) == 0 || !strings.Contains(checked.Diagnostics[0].Message, want) {
			t.Fatal(source, checked.Diagnostics)
		}
	}
}
