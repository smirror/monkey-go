package conformance

import (
	"io"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"monkey-go/src/vm"
	"strings"
	"testing"
)

// Start at the same byte source. Materializing input is part of eager and
// Iterator costs. Separate Iterator benchmarks start from an existing array.
func BenchmarkRuntimeArrayStorageStream(b *testing.B) {
	const input = "input_stream()"
	const array = input + ".collect().unwrapOr([])"
	const pipeline = ".map(fn(x){x.len()}).filter(fn(n){n>1})"
	const take = ".take(8)"
	const collect = ".collect()"
	const unwrap = ".unwrapOr([])"
	for _, tc := range []struct {
		name, source string
		want         int
	}{
		{"full_eager", array + pipeline, 512},
		{"full_iterator", array + ".iter()" + pipeline + collect, 512},
		{"full_stream", input + pipeline + collect + unwrap, 512},
		{"first_eager", array + pipeline + ".iter()" + take + collect, 8},
		{"first_iterator", array + ".iter()" + pipeline + take + collect, 8},
		{"first_stream", input + pipeline + take + collect + unwrap, 8},
	} {
		b.Run(tc.name, func(b *testing.B) {
			checked := checkPerformance(b, expandPerformance(b, parsePerformance(b, tc.source)))
			lowered := lowerPerformance(b, checked)
			compiled := compilePerformance(b, checked)
			b.Run("interp", func(b *testing.B) {
				benchStream(b, tc.want, func(lines *programio.Lines) object.Object {
					env := evaluator.NewRuntimeEnvironmentWithOptions(evaluator.RuntimeOptions{Out: io.Discard, Stdin: lines})
					return evaluator.Eval(lowered, env)
				})
			})
			b.Run("vm", func(b *testing.B) {
				benchStream(b, tc.want, func(lines *programio.Lines) object.Object {
					r := vm.RunWithOptions(compiled, vm.Options{Stdin: lines})
					if len(r.Diagnostics) > 0 {
						b.Fatal(r.Diagnostics)
					}
					return r.Value
				})
			})
		})
	}
}

func benchStream(b *testing.B, want int, run func(*programio.Lines) object.Object) {
	data := strings.Repeat("x\nxx\n", 512)
	create := func() retentionRoot {
		lines := programio.NewLines(strings.NewReader(data))
		return run(lines).(*object.Array)
	}
	b.ReportAllocs()
	var root retentionRoot
	for b.Loop() {
		root = create()
	}
	if root.Len() != want {
		b.Fatal("wrong stream result length", root.Len())
	}
	for i := range want {
		if v, ok := root.(*object.Array).At(int64(i)); !ok || v.Inspect() != "2" {
			b.Fatal("unexpected stream result")
		}
	}
	root = nil
	b.ReportMetric(liveHeapPerRoot(create, 128), "retained-B/root")
}
