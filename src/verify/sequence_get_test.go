package verify_test

import (
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestBuildCoordinateVectorQueries(t *testing.T) {
	for _, source := range []string{
		"fn f(a:Array<i64>,c:Array<i64>){a.get(c).isSome()}",
		"fn f(){[1,2;3,4].get([1,0]).unwrapOr(0)==3}",
		"fn f(){let c=[0]; [1;2].get(c)==none()}",
	} {
		q := build(t, source, verify.Options{Function: "f"})
		for _, want := range []string{"seq.nth", "seq.len"} {
			if !strings.Contains(q.Script(), want) {
				t.Fatalf("coordinate query missing %s", want)
			}
		}
	}
}
