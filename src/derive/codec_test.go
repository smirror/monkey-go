package derive

import (
	"crypto/sha256"
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

const packet Schema = `export struct Packet { id:u8, active:Bool, code:u8 }`

const handCodec = `fn handEncode(p:schema.Packet)->[u8] {
    let bit:u8 = if p.active { 1 } else { 0 };
    [p.id,bit,p.code]
}
fn handDecode(b:[u8])->schema.Packet? {
    if b.len() != 3 { return none() }
    let bit = b.get(1)?
    if bit > 1 { return none() }
    some(schema.Packet{id:b.get(0)?,active:bit != 0,code:b.get(2)?})
}
`

func TestCodecRoundTrip(t *testing.T) {
	source, d := packet.Codec("Packet")
	if len(d) != 0 {
		t.Fatal(d)
	}
	runBoth(t, packet, source+handCodec+`
fn valid(p:schema.Packet, expected:[u8])->Bool {
    encode(p)==expected && encode(p)==handEncode(p) &&
    decode(encode(p))==some(p) && decode(expected)==handDecode(expected)
}
fn invalid(input:[u8])->Bool {
    !decode(input).isSome() && decode(input)==handDecode(input)
}
let a = schema.Packet{id:0,active:true,code:255}
let b = schema.Packet{id:255,active:false,code:0};
(valid(a,[0,1,255]),valid(b,[255,0,0]),invalid([]),invalid([1,0]),
 invalid([1,0,3,4]),invalid([1,2,3]),invalid([1,255,3]))`, "(true, true, true, true, true, true, true)")
}

func TestCodecInputs(t *testing.T) {
	first, d := packet.Codec("Packet")
	if len(d) != 0 {
		t.Fatal(d)
	}
	if again, d := packet.Codec("Packet"); len(d) != 0 || again != first {
		t.Fatal(again, d)
	}
	want := fmt.Sprintf("// codec-v1 schema.mk sha256=%x codec.mk sha256=%x", sha256.Sum256([]byte(packet)), sha256.Sum256([]byte(codecProgram)))
	if !strings.Contains(first, want) {
		t.Fatal(first)
	}
	if edited, d := (packet + "\n").Codec("Packet"); len(d) != 0 || edited == first {
		t.Fatal(edited, d)
	}
	const reordered Schema = `export struct Packet { active:Bool, code:u8, id:u8 }`
	source, d := reordered.Codec("Packet")
	if len(d) != 0 {
		t.Fatal(d)
	}
	runBoth(t, reordered, source+`encode(schema.Packet{id:7,active:true,code:4})`, "[1, 4, 7]")
}

func TestCodecIsolation(t *testing.T) {
	// If schema code runs during the build this initializer will fail. Its
	// macros cannot capture calls inside the trusted generator either.
	const s Schema = `let trap=1/0; macro codec(x,y){ false }; macro column(x,y){ 0 }; export struct Safe{value:u8}`
	if source, d := s.Codec("Safe"); len(d) != 0 || !strings.Contains(source, "[value.value]") {
		t.Fatal(source, d)
	}
	for _, tc := range []struct {
		s            Schema
		name, reason string
	}{
		{packet, `Packet"); print(0); ("`, "public closed"},
		{`export struct P{}`, "P", "1 to 32"},
		{`export struct P{x:i64}`, "P", "u8 or Bool for x"},
		{`export struct P{x:[u8]}`, "P", "u8 or Bool for x"},
		{`let x=import("schema.mk");export struct P{x:u8}`, "P", "cyclic"},
		{`let x=import("other.mk");export struct P{x:u8}`, "P", "not_found"},
	} {
		source, d := tc.s.Codec(tc.name)
		if source != "" || len(d) == 0 || !strings.Contains(d[0].Message, tc.reason) || d[0].Span.Source.Name != "schema.mk" {
			t.Errorf("%s: %s %v", tc.reason, source, d)
		}
	}
}

func TestCodecGeneratedLimit(t *testing.T) {
	var fields []string
	for i := 0; i < maxFields; i++ {
		fields = append(fields, fmt.Sprintf("b%d:Bool", i))
	}
	s := Schema("export struct Flags{" + strings.Join(fields, ",") + "}")
	source, d := s.Codec("Flags")
	if source != "" || len(d) != 1 || !strings.Contains(d[0].Message, "node limit") ||
		d[0].Span.Source.Name != "codec.generated.mk" || len(d[0].Stack) != 1 || d[0].Stack[0].Span.Source.Name != "schema.mk" {
		t.Fatal(source, d)
	}
}

// Test-only Go implementation of the same emitter for byte-for-byte and
// build-cost comparison. Share the wire version and provenance envelope.
func goCodec(name string, info Info) (string, []diagnostic.Diagnostic) {
	fields := info.Root.Fields()
	if len(fields) == 0 || len(fields) > maxFields {
		return "", reject(info.Definition, "invalid field count")
	}
	var writes, reads []string
	var guards strings.Builder
	for i, field := range fields {
		write := "value." + field.Name
		read := fmt.Sprintf("data.get(%d)?", i)
		switch field.Type.Kind() {
		case types.Boolean:
			write = "if " + write + " { u8(1) } else { u8(0) }"
			fmt.Fprintf(&guards, "    if %s > 1 { return none() }\n", read)
			read += " == 1"
		default:
			if !types.Equal(field.Type, types.U8) {
				return "", reject(info.Definition, "unsupported field")
			}
		}
		writes = append(writes, write)
		reads = append(reads, field.Name+": "+read)
	}
	return codecHeader(info) + fmt.Sprintf(`fn encode(value: schema.%s) -> [u8] {
    [%s]
}
fn decode(data: [u8]) -> schema.%s? {
    if data.len() != %d { return none() }
%s    some(schema.%s { %s })
}
`, name, strings.Join(writes, ", "), name, len(fields), guards.String(), name, strings.Join(reads, ", ")), nil
}

func TestGoCodecComparison(t *testing.T) {
	for _, s := range []Schema{packet, `export struct Packet{x:u8}`, `export struct Packet{x:Bool,y:Bool}`} {
		got, d := s.Codec("Packet")
		want, other := s.generate("Packet", "codec", goCodec)
		if len(d) != 0 || len(other) != 0 || got != want {
			t.Fatal(got, want, d, other)
		}
	}
}

func BenchmarkCodecBuild(b *testing.B) {
	cached, d := packet.Codec("Packet")
	if len(d) != 0 {
		b.Fatal(d)
	}
	for _, tc := range []struct {
		name string
		emit emitter
	}{{"Go", goCodec}, {"Monkey", monkeyCodec}, {"external-reuse", nil}} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if tc.emit == nil {
					s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: packet})
					if r := s.Analyze("cached.mk", cached); len(r.Diagnostics) != 0 {
						b.Fatal(r.Diagnostics)
					}
					continue
				}
				if got, d := packet.generate("Packet", "codec", tc.emit); len(d) != 0 || got != cached {
					b.Fatal(got, d)
				}
			}
			b.ReportMetric(float64(len(cached)), "source-B")
		})
	}
}

func BenchmarkCodecRoundTrips(b *testing.B) {
	source, d := packet.Codec("Packet")
	if len(d) != 0 {
		b.Fatal(d)
	}
	const loop = `fn run()->Bool {
    let v=schema.Packet{id:9,active:true,code:255}
    for i in range(128) { if decode(encode(v)) != some(v) { return false } }
    true
}
run()`
	modules := engine.ModuleOptions{Source: packet}
	handLoop := strings.NewReplacer("decode", "handDecode", "encode", "handEncode").Replace(loop)
	for name, program := range map[string]string{"generated": source + loop, "hand": prelude + handCodec + handLoop} {
		for _, backend := range []string{"interpreter", "vm"} {
			b.Run(name+"/"+backend, func(b *testing.B) {
				for b.Loop() {
					var r engine.Result
					if backend == "vm" {
						r = vmrepl.NewSessionWithModules(vm.Options{}, modules).Execute("bench.mk", program)
					} else {
						r = engine.NewSession(engine.Options{Typed: true, Modules: modules}).Execute("bench.mk", program)
					}
					if len(r.Diagnostics) != 0 || r.Value.Inspect() != "true" {
						b.Fatal(r.Diagnostics, r.Value)
					}
				}
			})
		}
	}
}
