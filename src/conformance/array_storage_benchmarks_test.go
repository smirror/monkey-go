package conformance

import (
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"testing"
)

var arrayModes = []struct {
	name string
	mode object.ArrayStorageMode
}{
	{"boxed", object.BoxedArrays}, {"chunked", object.ChunkedArrays}, {"packed", object.PackedArrays}, {"adaptive", object.AdaptiveArrays},
}

func TestExperimentalArrayWorkloadParity(t *testing.T) {
	for _, mode := range arrayModes {
		t.Run(mode.name, func(t *testing.T) {
			for _, w := range storageWorkloads() {
				t.Run(w.name, func(t *testing.T) {
					session := engine.NewSession(engine.Options{Typed: true, Stdout: io.Discard, ExperimentalArrayStorage: mode.mode})
					requirePerformanceResult(t, session.Execute("bench.mk", w.source), w.kind, w.want)
				})
			}
			for _, tc := range []struct{ source, kind, want string }{
				{`let mut a=[1,2]; let b=a; a[0]=3; (a,b)`, "TUPLE", "([3, 2], [1, 2])"},
				{`let a=[3,1,2]; a.sort().reverse().rest().map(fn(x){x*2}).filter(fn(x){x>2})`, "ARRAY", "[4]"},
				{`let mut state=1; let read=fn(){state}; let a=[read]; let b=a.push(read); state=42; b.get(-1).unwrapOr(read)()`, "INTEGER", "42"},
				{`let a=[1,"x"]; a.get(-1).unwrapOr("none")`, "STRING", "x"},
				{`let a=[[1,2],[3,4]]; match a.toMatrix(){Result.Ok(m)=>m.shape(), Result.Err(_)=>[0,0]}`, "ARRAY", "[2, 2]"},
			} {
				session := engine.NewSession(engine.Options{Typed: true, Stdout: io.Discard, ExperimentalArrayStorage: mode.mode})
				requirePerformanceResult(t, session.Execute("array.mk", tc.source), tc.kind, tc.want)
			}
		})
	}
}

func BenchmarkRuntimeArrayStorage(b *testing.B) {
	for _, w := range storageWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			program := lowerPerformance(b, checkPerformance(b, expandPerformance(b, parsePerformance(b, w.source))))
			for _, mode := range arrayModes {
				b.Run(mode.name+"/interp_execute", func(b *testing.B) {
					b.ReportAllocs()
					var result object.Object
					for b.Loop() {
						env := evaluator.NewRuntimeEnvironmentWithOptions(evaluator.RuntimeOptions{Out: io.Discard, ExperimentalArrayStorage: mode.mode})
						result = evaluator.Eval(program, env)
					}
					requirePerformanceValue(b, result, w.kind, w.want)
				})
				b.Run(mode.name+"/fresh_typed", func(b *testing.B) {
					b.ReportAllocs()
					var result engine.Result
					for b.Loop() {
						s := engine.NewSession(engine.Options{Typed: true, Stdout: io.Discard, ExperimentalArrayStorage: mode.mode})
						result = s.Execute("bench.mk", w.source)
					}
					requirePerformanceResult(b, result, w.kind, w.want)
				})
			}
		})
	}
}

// Keep the original #336 fixtures unchanged; these additional workloads
// distinguish initial construction, read-only use and repeated updates.
func storageWorkloads() []performanceWorkload {
	large := "[" + integerList(1024) + "]"
	return append(performanceWorkloads(), []performanceWorkload{
		{"large_append_4096", `let mut a:Array<i64>=[]; for i in range(4096){a=a.push(i)}; a.len()`, "INTEGER", "4096"},
		{"large_literal_scan_1024", `let a=` + large + `; let mut sum=0; for n in a{sum+=n}; sum`, "INTEGER", "523776"},
		{"record_hash_path", `struct P{rows:HashMap<String,Array<i64>>};let base=P{rows:{"row":` + large + `}};let mut h=base;for i in range(128){h.rows["row",511]=i}; (base.rows["row",511],h.rows["row",511])`, "TUPLE", "(511, 127)"},
		{"large_snapshot_updates_128", `let base=` + large + `; let mut a=base; for i in range(128){a[511]=i}; (base[511],a[511])`, "TUPLE", "(511, 127)"},
		{"large_single_update", `let a=` + large + `; let mut b=a; b[511]=7; (a[511],b[511])`, "TUPLE", "(511, 7)"},
		{"array_argument_updates", `fn updated(xs:Array<i64>)->Array<i64>{let mut a=xs; a[511]=7; a}; let base=` + large + `; let mut a=base; for i in range(64){a=updated(a)}; (base[511],a[511])`, "TUPLE", "(511, 7)"},
	}...)
}

// Host boxing is measured separately from the checked interpreter timings.
// Both storage construction and promotion occur outside the timed region.
func BenchmarkRuntimeArrayStorageHost(b *testing.B) {
	for _, mode := range arrayModes {
		b.Run(mode.name+"/copy_4096", func(b *testing.B) {
			values := make([]object.Object, 4096)
			for i := range values {
				values[i] = &object.Integer{Value: int64(i)}
			}
			array := object.NewArrayWithStorage(values, mode.mode)
			for range 3 {
				array, _ = array.With(0, &object.Integer{Value: 42})
			}
			b.ReportAllocs()
			var result []object.Object
			for b.Loop() {
				result = array.CopyElements()
			}
			if len(result) != 4096 || result[0].Inspect() != "42" || result[4095].Inspect() != "4095" {
				b.Fatal("host snapshot mismatch")
			}
		})
	}
}
