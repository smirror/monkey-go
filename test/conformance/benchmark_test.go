package conformance

import (
	"io"
	"monkey-go/src/engine"
	"testing"
)

// Fresh sessions include parse + macro expansion + evaluation. Use separate
// VM-only benchmarks for compiled execution once that backend is available.
func BenchmarkInterpreter(b *testing.B) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{"loop", "let mut sum = 0; for i in range(1000) { sum += i; } sum", "499500"},
		{"recursive", "let fib = fn(n) { if (n < 2) { n } else { fib(n - 1) + fib(n - 2) } }; fib(12)", "144"},
		{"array", "let mut a = []; for i in range(100) { a = push(a, i); } let s = map(a, fn(x) { x * 2 }); s[-1]", "198"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var result engine.Result
			for b.Loop() {
				result = interpreter(engine.Options{Stdout: io.Discard}).Execute("bench.mk", tc.source)
			}
			if len(result.Diagnostics) != 0 {
				b.Fatalf("unexpected diagnostic: %+v", result.Diagnostics)
			}
			if result.Value == nil {
				b.Fatal("missing result")
			}
			if got := result.Value.Inspect(); got != tc.want {
				b.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
