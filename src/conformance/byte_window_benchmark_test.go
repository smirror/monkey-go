package conformance

import (
	"fmt"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

type windowFixture struct {
	open func() Session
	size int
	want string
}

func benchmarkWindows(b *testing.B, variants []windowVariant, run func(windowFixture, *testing.B, windowVariant)) {
	for _, size := range windowSizes {
		data, want := size.packet()
		files := fileio.Access{Root: windowFile(b, data), Read: true}
		for _, backend := range windowEngines {
			fixture := windowFixture{
				open: func() Session { return backend.new(engine.Options{Files: files}) },
				size: len(data),
				want: want,
			}
			for _, variant := range variants {
				b.Run(fmt.Sprintf("%d/%s/%s", fixture.size, backend.name, variant.name), func(b *testing.B) {
					run(fixture, b, variant)
				})
			}
		}
	}
}

func BenchmarkByteWindowParse(b *testing.B) {
	benchmarkWindows(b, windowReaders, windowFixture.parse)
}

func (f windowFixture) parse(b *testing.B, reader windowVariant) {
	program := windowProgram(reader.expr)
	var session Session
	b.ReportAllocs()
	// Bound accumulated VM code. Exclude file loading, widening,
	// module initialization and the first (checked) parse.
	for i := 0; b.Loop(); i++ {
		if i%16 == 0 {
			b.StopTimer()
			session = f.open()
			requirePerformanceResult(b, session.Execute("setup.mk", program), "OPTION", f.want)
			b.StartTimer()
		}
		requirePerformanceResult(b, session.Execute("read.mk", "parse()"), "OPTION", f.want)
	}
}

// Keep only the first ID from each independent read, not the session or a
// global input. Group values so record layout and GC noise are amortized.
func BenchmarkByteWindowKeep(b *testing.B) {
	benchmarkWindows(b, []windowVariant{
		{"slice", `data[4:8]`},
		{"tensor", `dense.sliceAxis(0,4,8).flatten()`},
		{"view", `v`},
		{"owned", `owned(v)`},
		{"offset", `readAt(data,4)`},
	}, windowFixture.keepIDs)
}

func (f windowFixture) keepIDs(b *testing.B, keep windowVariant) {
	count := min(128, (2<<20)/f.size)
	program := byteWindow + `
	let fs=import("std:fs")
	fn keep(i:i64) {
		let data=fs.readBytes("data").unwrapOr([])
		let dense:Tensor<u8>=data
		let v=part(whole(data),4,4).unwrapOr(whole([]));
		` + keep.expr + `
	}
	` + fmt.Sprintf(`range(%d).iter().map(keep).collect()`, count)
	create := func() *object.Array {
		s := f.open()
		result := s.Execute("keep.mk", program)
		if len(result.Diagnostics) != 0 {
			b.Fatal(result.Diagnostics)
		}
		roots, ok := result.Value.(*object.Array)
		if !ok {
			b.Fatalf("expected retention batch array, got %T", result.Value)
		}
		if roots.Len() != count {
			b.Fatalf("retained %d IDs, want %d", roots.Len(), count)
		}
		for i := range count {
			v, _ := roots.At(int64(i))
			checkKeptID(b, keep.name, v, f.size)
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
		if got := base.(*object.Array).Len(); got != size {
			b.Fatalf("retained base length %d, want %d", got, size)
		}
		if start.Inspect() != "4" || n.Inspect() != "4" {
			b.Fatalf("retained window start=%s size=%s, want 4 and 4", start.Inspect(), n.Inspect())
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
				benchmarkStorageSlice(b, values, mode.mode, n)
			})
		}
	}
}

func benchmarkStorageSlice(b *testing.B, values []object.Object, mode object.ArrayStorageMode, n int) {
	create := func() *object.Array { return object.NewArrayWithStorage(values, mode) }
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
}
