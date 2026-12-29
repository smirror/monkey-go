package derive

import (
	"crypto/sha256"
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"strings"
	"testing"
)

const packet Schema = `export struct Packet { id:u8, active:Bool, code:u8 }`

const handCodec = `fn handEncode(p:schema.Packet)->Array<u8> {
    let bit:u8 = if p.active { 1 } else { 0 };
    [p.id,bit,p.code]
}
fn handDecode(b:Array<u8>)->Option<schema.Packet> {
    if b.len() != 3 { return none() }
    let bit = b.get(1)?
    if bit > 1 { return none() }
    some(schema.Packet{id:b.get(0)?,active:bit != 0,code:b.get(2)?})
}
`

func packetCodec(t testing.TB, s Schema) string {
	t.Helper()
	source, d := s.Codec("Packet")
	if len(d) != 0 {
		t.Fatal(d)
	}
	return source
}

func TestCodecRoundTrip(t *testing.T) {
	source := packetCodec(t, packet)
	runBoth(t, packet, source+handCodec+`
fn valid(p:schema.Packet, expected:Array<u8>)->Bool {
    encode(p)==expected && encode(p)==handEncode(p) &&
    decode(encode(p))==some(p) && decode(expected)==handDecode(expected)
}
fn invalid(input:Array<u8>)->Bool {
    !decode(input).isSome() && decode(input)==handDecode(input)
}
let a = schema.Packet{id:0,active:true,code:255}
let b = schema.Packet{id:255,active:false,code:0};
(valid(a,[0,1,255]),valid(b,[255,0,0]),invalid([]),invalid([1,0]),
 invalid([1,0,3,4]),invalid([1,2,3]),invalid([1,255,3]))`, "(true, true, true, true, true, true, true)")
}

func TestCodecInputs(t *testing.T) {
	first := packetCodec(t, packet)
	if again := packetCodec(t, packet); again != first {
		t.Fatalf("non-deterministic codec:\n%s\n%s", first, again)
	}
	want := fmt.Sprintf("// codec-v1 schema.mk sha256=%x codec.mk sha256=%x", sha256.Sum256([]byte(packet)), sha256.Sum256([]byte(codecProgram)))
	if !strings.Contains(first, want) {
		t.Fatal(first)
	}
	if packetCodec(t, packet+"\n") == first {
		t.Fatal("schema edit did not change provenance")
	}
	const reordered Schema = `export struct Packet { active:Bool, code:u8, id:u8 }`
	source := packetCodec(t, reordered)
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
		{`export struct P{x:Array<u8>}`, "P", "u8 or Bool for x"},
		{`let x=import("schema.mk");export struct P{x:u8}`, "P", "cyclic"},
		{`let x=import("other.mk");export struct P{x:u8}`, "P", "not_found"},
	} {
		source, d := tc.s.Codec(tc.name)
		r := requireRejection(t, source, d, tc.reason)
		if r.Span.Source.Name != "schema.mk" {
			t.Error(diagnostic.Format(r))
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
	r := requireRejection(t, source, d, "node limit")
	if len(d) != 1 || r.Span.Source.Name != "codec.generated.mk" {
		t.Fatal(d)
	}
	checkOrigin(t, r, "derive codec for Flags", 1)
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
	return codecHeader(info) + fmt.Sprintf(`fn encode(value: schema.%s) -> Array<u8> {
    [%s]
}
fn decode(data: Array<u8>) -> Option<schema.%s> {
    if data.len() != %d { return none() }
%s    some(schema.%s { %s })
}
`, name, strings.Join(writes, ", "), name, len(fields), guards.String(), name, strings.Join(reads, ", ")), nil
}

func TestGoCodecComparison(t *testing.T) {
	for _, s := range []Schema{packet, `export struct Packet{x:u8}`, `export struct Packet{x:Bool,y:Bool}`} {
		got := packetCodec(t, s)
		want, d := s.generate("Packet", "codec", goCodec)
		if len(d) != 0 || got != want {
			t.Fatal(got, want, d)
		}
	}
}

func BenchmarkCodecBuild(b *testing.B) {
	cached := packetCodec(b, packet)
	for name, emit := range map[string]emitter{"Go": goCodec, "Monkey": monkeyCodec} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if got, d := packet.generate("Packet", "codec", emit); len(d) != 0 || got != cached {
					b.Fatal(got, d)
				}
			}
			b.ReportMetric(float64(len(cached)), "source-B")
		})
	}
	b.Run("external-reuse", benchmarkCheck(packet, cached))
}

func BenchmarkCodecRoundTrips(b *testing.B) {
	source := packetCodec(b, packet)
	const loop = `fn run()->Bool {
    let v=schema.Packet{id:9,active:true,code:255}
    for i in range(128) { if decode(encode(v)) != some(v) { return false } }
    true
}
run()`
	handLoop := strings.NewReplacer("decode", "handDecode", "encode", "handEncode").Replace(loop)
	benchmarkRoundTrips(b, "generated", source+loop)
	benchmarkRoundTrips(b, "hand", prelude+handCodec+handLoop)
}

func benchmarkRoundTrips(b *testing.B, name, program string) {
	modules := engine.ModuleOptions{Source: packet}
	for backend, run := range backends {
		b.Run(name+"/"+backend, func(b *testing.B) {
			for b.Loop() {
				r := run(modules, program)
				if len(r.Diagnostics) != 0 {
					b.Fatal(r.Diagnostics)
				}
				if r.Value == nil || r.Value.Inspect() != "true" {
					b.Fatalf("roundtrip failed: %v", r.Value)
				}
			}
		})
	}
}
