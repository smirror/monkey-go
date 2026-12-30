package verify_test

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/verify"
)

func TestNormalizedCallVerificationBoundary(t *testing.T) {
	opts := verify.Options{Function: "f", Prove: true}
	const prefix = `struct P{x:i64};method P.id<T>(self,x:T)->T{x};fn id<T>(x:T)->T{x};fn f(p:P){`
	inferred := build(t, prefix+`p.id(id(p.x))==p.x}`, opts)
	explicit := build(t, prefix+`p.id<i64>(id<i64>(p.x))==p.x}`, opts)
	if inferred.Script() != explicit.Script() {
		t.Fatal("different proof obligations for identical instantiations")
	}
	checked := engine.AnalyzeTypes("index.mk", `fn f(x:i64){(fn(y:i64){y},0)[0](x)==x}`)
	if checked.Next == nil {
		t.Fatal(checked.Diagnostics)
	}
	_, err := verify.Build(checked, opts)
	if err == nil || !strings.Contains(err.Error(), "only direct calls") {
		t.Fatalf("value-indexed call must remain unsupported: %v", err)
	}
}
