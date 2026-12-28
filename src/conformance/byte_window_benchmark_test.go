package conformance

import (
	"fmt"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func BenchmarkByteWindowParse(b *testing.B) {
	for _, size := range windowSizes {
		data, want := size.packet()
		files := fileio.Access{Root: windowFile(b, data), Read: true}
		for _, backend := range windowEngines {
			for _, reader := range windowReaders {
				b.Run(fmt.Sprintf("%d/%s/%s", len(data), backend.name, reader.name), func(b *testing.B) {
					program := windowProgram(reader.expr)
					var session Session
					b.ReportAllocs()
					// Bound accumulated VM code. Exclude file loading, widening,
					// module initialization and the first (checked) parse.
					for i := 0; b.Loop(); i++ {
						if i%16 == 0 {
							b.StopTimer()
							session = backend.new(engine.Options{Files: files})
							requirePerformanceResult(b, session.Execute("setup.mk", program), "OPTION", want)
							b.StartTimer()
						}
						requirePerformanceResult(b, session.Execute("read.mk", "parse()"), "OPTION", want)
					}
				})
			}
		}
	}
}

// Keep only the first ID from each independent read, not the session or a
// global input. Group values so record layout and GC noise are amortized.
func BenchmarkByteWindowKeep(b *testing.B) {
	for _, size := range windowSizes {
		data, _ := size.packet()
		files := fileio.Access{Root: windowFile(b, data), Read: true}
		for _, backend := range windowEngines {
			for _, keep := range []struct{ name, expr string }{
				{"slice", `data[4:8]`},
				{"tensor", `dense.sliceAxis(0,4,8).flatten()`},
				{"view", `v`},
				{"owned", `owned(v)`},
				{"offset", `readAt(data,4)`},
			} {
				b.Run(fmt.Sprintf("%d/%s/%s", len(data), backend.name, keep.name), func(b *testing.B) {
					benchmarkKeptIDs(b, backend.new, files, len(data), keep.name, keep.expr)
				})
			}
		}
	}
}

func benchmarkKeptIDs(b *testing.B, newSession Factory, files fileio.Access, size int, name, expr string) {
	count := min(128, (2<<20)/size)
	program := byteWindow + `
	let fs=import("std:fs")
	fn keep(i:i64) {
		let data=fs.readBytes("data").unwrapOr([])
		let dense:Tensor<u8>=data
		let v=part(whole(data),4,4).unwrapOr(whole([]));
		` + expr + `
	}
	` + fmt.Sprintf(`range(%d).iter().map(keep).collect()`, count)
	create := func() *object.Array {
		s := newSession(engine.Options{Files: files})
		result := s.Execute("keep.mk", program)
		roots, ok := result.Value.(*object.Array)
		if !ok || len(result.Diagnostics) != 0 || roots.Len() != count {
			b.Fatal("invalid retention batch", result.Diagnostics)
		}
		for i := range count {
			v, _ := roots.At(int64(i))
			checkKeptID(b, name, v, size)
		}
		return roots
	}
	for b.Loop() {
		create()
	}
	b.ReportMetric(liveHeapPerRoot(create, 4)/float64(count), "retained-B/ID")
}

func checkKeptID(b *testing.B, name string, v object.Object, size int) {
	b.Helper()
	if name == "view" {
		w := v.(*object.Record)
		base, _ := w.Get("base")
		start, _ := w.Get("start")
		n, _ := w.Get("size")
		if base.(*object.Array).Len() != size || start.Inspect() != "4" || n.Inspect() != "4" {
			b.Fatal("invalid retained window")
		}
		v = base.(*object.Array).Slice(4, 8)
	}
	want := "[129, 35, 69, 103]"
	if name == "offset" {
		want = "Some(2166572391)"
	}
	if v.Inspect() != want {
		b.Fatalf("kept %s, want %s", v.Inspect(), want)
	}
}

// Isolate the existing immutable storage policy. std:fs always produces a
// boxed array; opting an interpreter into packed literals would not test it.
func BenchmarkByteWindowStorage(b *testing.B) {
	var bytes [256]object.Object
	for i := range bytes {
		bytes[i], _ = object.NewFixedInteger(types.U8, int64(i))
	}
	data, _ := windowSizes[len(windowSizes)-1].packet()
	values := make([]object.Object, len(data))
	for i, v := range data {
		values[i] = bytes[v]
	}
	for _, mode := range arrayModes {
		if mode.mode == object.AdaptiveArrays {
			continue
		}
		for _, n := range []int{4, len(data) * 3 / 4} {
			b.Run(fmt.Sprintf("%s/%d", mode.name, n), func(b *testing.B) {
				create := func() *object.Array { return object.NewArrayWithStorage(values, mode.mode) }
				base := create()
				stop := int64(4 + n)
				var section *object.Array
				b.ReportAllocs()
				for b.Loop() {
					section = base.Slice(4, stop)
				}
				if section.Len() != n || section.Slice(0, 4).Inspect() != "[129, 35, 69, 103]" {
					b.Fatal("incorrect storage slice")
				}
				b.ReportMetric(liveHeapPerRoot(func() *object.Array { return create().Slice(4, stop) }, retentionRoots), "retained-B/root")
			})
		}
	}
}
