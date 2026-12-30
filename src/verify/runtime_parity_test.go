package verify_test

import (
	"context"
	"fmt"
	"math/big"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// These are differential boundary tests, not a proof of the translator.
// Check an actual interpreter result against the independently generated
// SMT query at one safe and one overflowing input for every integer width.
func TestZ3FixedWidthBoundaryParity(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, width := range []int{8, 16, 32, 64, 128} {
		for _, signed := range []bool{false, true} {
			bits := width
			prefix := "u"
			if signed {
				bits--
				prefix = "i"
			}
			typ := fmt.Sprintf("%s%d", prefix, width)
			maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
			for _, delta := range []int64{1, 0} {
				input := new(big.Int).Sub(maximum, big.NewInt(delta))
				t.Run(fmt.Sprintf("%s/max-minus-%d", typ, delta), func(t *testing.T) {
					source := fmt.Sprintf("fn target(x:%s)->%s{x+1}; fn pre(x:%s){let bound:%s=%s; x==bound}; fn post(x:%s,r:%s){let expected:%s=%s; r==expected}", typ, typ, typ, typ, input, typ, typ, typ, maximum)
					runtimeSource := source + fmt.Sprintf("; let arg:%s=%s; target(arg)", typ, input)
					runtime := engine.NewSession(engine.Options{Typed: true}).Execute("parity.mk", runtimeSource)
					want := verify.Verified
					if delta == 0 {
						want = verify.Failed
						if len(runtime.Diagnostics) == 0 || !strings.Contains(runtime.Diagnostics[0].Message, "overflow") {
							t.Fatalf("expected interpreter overflow: %+v", runtime)
						}
					} else if len(runtime.Diagnostics) != 0 || runtime.Value == nil || runtime.Value.Inspect() != maximum.String() {
						t.Fatalf("expected interpreter value %s: %+v", maximum, runtime)
					}
					q := build(t, source, verify.Options{Function: "target", Requires: "pre", Ensures: "post"})
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					result, err := verify.Solve(ctx, q)
					if err != nil || result.Status != want {
						t.Fatalf("SMT=%+v, err=%v, want=%s", result, err, want)
					}
				})
			}
		}
	}
}
