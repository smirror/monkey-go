package conformance

import (
	"testing"

	"monkey-go/src/object"
)

// Keep the loop and result identical while varying the call boundary (#525).
func BenchmarkPerformanceIntegerCalls(b *testing.B) {
	for _, tc := range []struct{ name, setup, update string }{
		{"inline", "", `x=x+1`},
		{"function", `fn step(x:i64)->i64{x+1};`, `x=step(x)`},
		{"capture", `let n=1;let step=fn(x:i64)->i64{x+n};`, `x=step(x)`},
		{"branch", `fn step(x:i64)->i64{x+1};`, `if i%2==0{x=step(x)}else{x=x+1}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			source := tc.setup + `let mut x=0;for i in range(1000){` + tc.update + `};x`
			checked := checkPerformance(b, expandPerformance(b, parsePerformance(b, source)))
			program := compilePerformance(b, checked)
			b.ReportAllocs()
			var value object.Object
			for b.Loop() {
				value = runPerformanceVM(b, program)
			}
			requirePerformanceValue(b, value, "INTEGER", "1000")
		})
	}
}
