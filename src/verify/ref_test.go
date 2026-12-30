package verify_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestRemovedReferencesFailBeforeVerification(t *testing.T) {
	for _, source := range []string{
		"fn f(){ref(1)}",
		"fn f(r:Ref<i64>){r.read()}",
		"fn f(){(1).write(2)}",
	} {
		r := engine.AnalyzeTypes("ref.mk", source)
		if len(r.Diagnostics) == 0 {
			t.Fatalf("accepted %s", source)
		}
	}
}
