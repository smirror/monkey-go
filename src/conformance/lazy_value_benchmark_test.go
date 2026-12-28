package conformance

import (
	"fmt"
	"strings"
	"testing"

	"monkey-go/src/object"
)

// Read the same prefix twice. Keep the representation alive alongside the
// checksum so the post-GC measurement includes any caches and captures.
func lazyWorkloads() []performanceWorkload {
	var rows []string
	for i := range 64 {
		rows = append(rows, fmt.Sprintf(`"%d,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15"`, i))
	}
	const program = `
		fn decode(raw:String)->Result<i64,String>{
			let mut sum=0
			for part in raw.split(","){sum+=i64.parse(part)?}
			ok(sum)
		}
		let rows=[%s]
		let limit=%d
		let fields=%s
		let mut total=0
		for pass in range(2){
			for field in %s {total+=%s.unwrapOr(-1)}
		};
		(total,fields)`
	var workloads []performanceWorkload
	for _, n := range []int{64, 8} {
		for _, tc := range []struct{ name, setup, read, value string }{
			{"eager", "rows.map(decode)", "fields[:limit]", "field"},
			{"thunk", "rows.map(fn(s){fn(){decode(s)}})", "fields[:limit]", "field()"},
			{"memo", "rows.map(fn(s){delay(fn(){decode(s)})})", "fields[:limit]", "field()"},
			{"iterator", "rows.iter().map(decode)", "fields.take(limit)", "field"},
			{"prefix", "rows.iter().map(decode).take(limit).collect()", "fields", "field"},
		} {
			source := fmt.Sprintf(program, strings.Join(rows, ","), n, tc.setup, tc.read, tc.value)
			if tc.name == "memo" {
				source = lazyValue + source
			}
			want := 2 * (120*n + n*(n-1)/2)
			workloads = append(workloads, performanceWorkload{fmt.Sprintf("%d/%s", n, tc.name), source, "INTEGER", fmt.Sprint(want)})
		}
	}
	return workloads
}

func lazyExecutors(t testing.TB, w performanceWorkload) (interp, machine func() object.Object) {
	checked := checkPerformance(t, expandPerformance(t, parsePerformance(t, w.source)))
	lowered := lowerPerformance(t, checked)
	compiled := compilePerformance(t, checked)
	return func() object.Object { return evalPerformance(lowered) }, func() object.Object { return runPerformanceVM(t, compiled) }
}

func checkLazyChecksum(t testing.TB, w performanceWorkload, root object.Object) {
	t.Helper()
	pair, ok := root.(*object.Tuple)
	if !ok || len(pair.Elements) != 2 {
		t.Fatalf("expected checksum and fields, got %v", root)
	}
	requirePerformanceValue(t, pair.Elements[0], w.kind, w.want)
}

func TestLazyValueWorkloads(t *testing.T) {
	for _, w := range lazyWorkloads() {
		t.Run(w.name, func(t *testing.T) {
			interp, machine := lazyExecutors(t, w)
			for _, run := range []func() object.Object{interp, machine} {
				checkLazyChecksum(t, w, run())
			}
		})
	}
}

func BenchmarkLazyValue(b *testing.B) {
	for _, w := range lazyWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			interp, machine := lazyExecutors(b, w)
			bench := func(b *testing.B, run func() object.Object) {
				b.ReportAllocs()
				var root object.Object
				for b.Loop() {
					root = run()
				}
				checkLazyChecksum(b, w, root)
				b.ReportMetric(liveHeapPerRoot(run, 32), "retained-B/root")
			}
			b.Run("interp", func(b *testing.B) { bench(b, interp) })
			b.Run("vm", func(b *testing.B) { bench(b, machine) })
		})
	}
}
