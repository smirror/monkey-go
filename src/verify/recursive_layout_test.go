package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestRecursiveLayoutIsRejected(t *testing.T) {
	for _, source := range []string{
		`enum List{Nil,Cons(i64,HashMap<i64,List>)}; fn f(xs:List)->Bool{xs==xs}`,
		`struct Tree{children:Array<HashMap<String,Tree>>}; fn f(xs:Tree)->Bool{xs==xs}`,
	} {
		checked := engine.AnalyzeTypes("recursive.mk", source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		_, err := verify.Build(checked, verify.Options{Function: "f", Prove: true})
		if err == nil || !strings.Contains(err.Error(), "recursive nominal layouts") {
			t.Fatalf("expected recursive layout diagnostic, got %v", err)
		}
	}
}
