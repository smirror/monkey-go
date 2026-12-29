package conformance

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
)

//go:embed testdata/byte_window.mk
var byteWindow string

func TestByteWindowSnapshots(t *testing.T) {
	checkValue(t, bytesModule+byteWindow+`
		let mut data: Array<u8> = [0,1,18,52,86,120,6,7]
		let mut dense: Tensor<u8> = data
		let region = dense.sliceAxis(0,1,7)
		let slice = data[1:7]
		let outer = part(whole(data),1,6).unwrapOr(whole([]))
		let inner = part(outer,1,4).unwrapOr(whole([]))
		let mut copy = owned(inner)
		let round = whole(copy)
		data[2] = 255
		dense[2] = 254
		copy[0] = 253;
		(data[2],dense[2],copy[0],word(inner),word(round),b.readU32BE(slice[1:5]),
		 b.readU32BE(region.sliceAxis(0,1,5).flatten()),owned(inner)==b.u32BE(305419896),
		 b.readU32LE(owned(inner)))`,
		"(255, 254, 253, Some(305419896), Some(305419896), Some(305419896), Some(305419896), true, Some(2018915346))")
}

func TestByteWindowBounds(t *testing.T) {
	checkValue(t, bytesModule+byteWindow+`
		let data: Array<u8> = [0,255,255,255,255,0]
		let v = part(whole(data),1,4).unwrapOr(whole([]))
		let empty = part(v,4,0)
		let max = 9223372036854775807;
		(word(v),part(v,-1,1),part(v,0,-1),part(v,5,0),part(v,1,4),
		 part(v,max,1),part(v,1,max),empty.isSome(),empty.unwrapOr(v).base.len(),
		 owned(empty.unwrapOr(v)),word(empty.unwrapOr(v)),part(whole([]),0,0).isSome(),
		 word(part(v,0,3).unwrapOr(v)),word(whole(data)),readAt(data,-1),readAt(data,max),
		 readAt(data,3),b.readU32BE(data[3:99]),data[4:1],data[-2:99])`,
		"(Some(4294967295), None, None, None, None, None, None, true, 0, [], None, true, None, None, None, None, None, None, [], [255, 0])")
	for source, message := range map[string]string{
		`let v=whole([1]); v.base[0]=2`:                "immutable",
		`let t:Tensor<u8>=[u8(1)]; t.sliceAxis(1,0,1)`: "axis out of range",
	} {
		got := compareChecked(t, byteWindow+source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, message) {
			t.Errorf("%s: %+v", source, got)
		}
	}
}

var windowEngines = []struct {
	name string
	new  Factory
}{{"interp", checkedInterpreter}, {"vm", checkedVM}}

func windowFile(t testing.TB, data []byte) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	if err := root.WriteFile("data", data, 0600); err != nil {
		t.Fatal(err)
	}
	return root
}

const windowInput = `let fs=import("std:fs");let data=fs.readBytes("data").unwrapOr([]);`

func TestByteWindowFileLifetime(t *testing.T) {
	for _, backend := range windowEngines {
		t.Run(backend.name, func(t *testing.T) {
			root := windowFile(t, []byte{9, 0, 255, 0, 42, 8})
			s := backend.new(engine.Options{Files: fileio.Access{Root: root, Read: true}})
			setup := byteWindow + `
			let fs=import("std:fs")
			fn load() {
				let data=fs.readBytes("data").unwrapOr([])
				part(whole(data),1,4).unwrapOr(whole([]))
			}
			let saved=load(); owned(saved)`
			out := s.Execute("load.mk", setup)
			requirePerformanceResult(t, out, "ARRAY", "[0, 255, 0, 42]")
			// Even a Go host reusing the exported boxed slots cannot alter saved.
			clear(out.Value.(*object.Array).Elements)
			if err := root.WriteFile("data", []byte{1}, 0600); err != nil {
				t.Fatal(err)
			}
			requirePerformanceResult(t, s.Execute("again.mk", `fs.readBytes("data")`), "RESULT", "Ok([1])")
			if err := root.Close(); err != nil {
				t.Fatal(err)
			}
			runtime.GC()
			requirePerformanceResult(t, s.Execute("later.mk", `(owned(saved),word(saved))`), "TUPLE", "([0, 255, 0, 42], Some(16711722))")
		})
	}
}

// Alternate payload lengths so that some headers are unaligned. The oracle
// uses the original numbers, not the decoder under test.
type windowInputSize struct{ frames, stride int }

func (s windowInputSize) packet() ([]byte, string) {
	var packet []byte
	var sum int64
	for i := range s.frames {
		n := s.stride - 8 + 2*(i%2) - 1
		id := uint32(0x81234567) + uint32(i)*257
		packet = binary.BigEndian.AppendUint32(packet, uint32(n))
		packet = binary.BigEndian.AppendUint32(packet, id)
		packet = append(packet, make([]byte, n)...)
		sum += int64(id)
	}
	return packet, fmt.Sprintf("Some(%d)", sum)
}

var windowSizes = []windowInputSize{{8, 32}, {256, 32}, {256, 1024}}

type windowVariant struct{ name, expr string }

// One common parser; only the expression used to read a field varies.
var windowReaders = []windowVariant{
	{"slice", `b.readU32BE(data[p:p+4])`},
	{"tensor", `b.readU32BE(dense.sliceAxis(0,p,p+4).flatten())`},
	{"sliceAt", `readAt(data[p:p+4],0)`},
	{"view", `word(part(root,p,4)?)`},
	{"offset", `readAt(data,p)`},
}

func windowProgram(expr string) string {
	return bytesModule + byteWindow + windowInput + `
	let dense: Tensor<u8> = data
	let root = whole(data)
	fn field(p:i64) -> Option<u32> { ` + expr + ` }
	fn parse() -> Option<i64> {
		let mut pos = 0
		let mut sum = 0
		while pos < data.len() {
			let n = i64(field(pos)?)
			let id = i64(field(pos+4)?)
			pos += 8
			if n > data.len() - pos { return none() }
			sum += id
			pos += n
		}
		some(sum)
	}
	parse()`
}

func TestByteWindowFrames(t *testing.T) {
	packet, want := windowSizes[0].packet()
	for _, input := range []struct {
		data []byte
		want string
	}{
		{packet, want}, {nil, "Some(0)"}, {packet[:3], "None"}, {packet[:7], "None"},
		{packet[:len(packet)-1], "None"}, {[]byte{255, 255, 255, 255, 0, 0, 0, 0}, "None"},
	} {
		root := windowFile(t, input.data)
		for _, backend := range windowEngines {
			for _, reader := range windowReaders {
				t.Run(fmt.Sprintf("%s/%s/%d", backend.name, reader.name, len(input.data)), func(t *testing.T) {
					s := backend.new(engine.Options{Files: fileio.Access{Root: root, Read: true}})
					requirePerformanceResult(t, s.Execute("frames.mk", windowProgram(reader.expr)), "OPTION", input.want)
				})
			}
		}
	}
}
