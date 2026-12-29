# Checked source generation (experimental)

This is a Go host API, not new Monkey syntax. Pass one UTF-8 [typed
module](../../docs/reference/typed-modules.md) as `schema.mk`:

```go
s := derive.Schema(`export struct Point { x: i64, y: i64 }`)
source, reports := s.Equality("Point")
if len(reports) != 0 { /* display diagnostic.Format; do not run */ return }
opts := engine.ModuleOptions{Source: s}
session := engine.NewSession(engine.Options{Typed: true, Modules: opts})
result := session.Execute("example.mk", source+`
let p = schema.Point{x:1,y:2}
derivedEqual(p,p)`)
// Check result.Diagnostics before using result.Value.
```

`source` is a checked entry prefix including the `schema` import. Reserve
its names and run it with the same schema, in a fresh typed interpreter or
VM session. Neither inspection nor generation executes schema initializers;
**running the entry does**. Treat it like other application code.

## Staging and visibility

`Schema.Inspect(exportName)` checks a module with `TypeSession.AnalyzeModule`.
It returns `Info.Root` (an immutable `*types.Type`), the export definition
span and receiver-bound public methods. Use `Fields`, `Variants` and
`Arguments` in declaration order; compare `NominalIdentity()` for families
and `types.Equal` for applications. IDs are local to a check, never
serialized. Methods are visited depth first, ordered by name per receiver.
The language exports the whole record layout with its type. Every reachable
nominal must be exported by the defining schema, including phantom arguments,
variant payloads and types in method signatures. An exported `Box<T>` needs
a closed use such as `Box<i64>` in the graph. Open roots, conditional or
still-generic methods, independent types and dynamic interfaces are rejected.
There is no runtime member lookup, method body API or filesystem grant.

Hygienic macros operate **before** name and type resolution. Giving them
partial layouts would introduce ordering and re-entry problems. Instead one
explicit request emits once **after** checking the schema and checks a new
entry against the same pinned module. No changes to ordinary builds, REPL
state or macro expansion. Compared with injecting typed ASTs this costs a
parse but gives normal resolution, type checking and readable source.
Diagnostics retain generated file/line and append a derive frame at the
schema declaration; input errors retain their original locations.

`Equality` emits `derivedEqual` over nested structs with integer, Boolean or
String leaves (empty structs compare true). Enum metadata is available but
sum comparison, containers, floats and recursion through them are not.
Metadata traversal remembers visited applications, with depth 12 and 256
visits including repeated edges and variants. Equality separately bounds
expanded paths to the same limits and 32 scalar comparisons. Names emitted
from metadata are ASCII identifiers of at most 64 bytes. At most 16 KiB is
passed to the checker; the checked entry must fit 512 AST nodes. These are
generation limits, not a sandbox for the ordinary compiler. There is no
recursive generation or public emitter callback.

## Cost

`GOMAXPROCS=3 go test -count=1 -bench=Equality -benchmem -benchtime=500ms ./src/derive`
on Apple M4 Pro, darwin/arm64, Go 1.27.5, one sample (not a threshold):

| Fresh check of three leaves including `Box<i64>` | µs/op | allocated B/op | entry bytes |
| --- | ---: | ---: | ---: |
| Handwritten | 57.1 | 134665 | 155 |
| Inspect, derive and check | 60.1 | 145930 | 176 |

Both include schema analysis, neither includes execution or VM compilation.
The source byte difference includes formatting. At introduction the adapter
and equality emitter cost 262 non-test Go lines (`wc -l`), plus 177 test
lines, versus a three-line handwritten function. The trade is avoiding one
manually synchronized field list per application, not faster compilation.

## Monkey binary codec PoC

`Schema.Codec("Packet")` returns the same checked entry prefix as the
explicit build tool below. The schema is real Monkey module source, not a
second schema language. For `schema.mk` containing
`export struct Packet { id:u8, active:Bool, code:u8 }`, run from the repo
root with an application directory `app/`:

```sh
go run ./cmd/monkey-codec Packet < app/schema.mk > app/packet.generated.mk &&
    cat app/packet.generated.mk app/body.mk > app/main.mk &&
    go run . check --types --module-root app app/main.mk &&
    go run . run --types --module-root app app/main.mk &&
    go run . run --engine=vm --module-root app app/main.mk
```

```monkey
// body.mk
let p = schema.Packet { id: 7, active: true, code: 255 }
print(encode(p))                   // [7, 1, 255]
print(decode(encode(p)) == some(p)) // true
print(decode([7, 2, 255]))         // None
```

Wire v1 uses one byte per field in declaration order. Only flat structs of
1–32 `u8` or `Bool` fields are candidates; the shared node budget can reject
smaller inputs too (32 Boolean fields exceed it). `decode(Array<u8>)` returns
`None` on wrong length or a Boolean byte other than 0 or 1. There is no
in-band version tag, padding, compatibility negotiation or inferred schema
evolution. Reordering fields changes the protocol, even if types still check.

### Boundary and dependencies

1. The command reads bounded stdin, never a path from the schema. The host
   checks `schema.mk` as above; it cannot read other file modules. The normal
   module graph rejects cycles. The output isn't a schema dependency.
2. Only the validated public type name and ordered `(String, Bool)` pairs
   (identifier, is-Boolean) enter a **separate** fresh typed interpreter as
   quoted literals. No schema source, initializers, macros, type IDs, module
   reader, file grants, program input or host callbacks enter it. Its only
   program is the trusted embedded [codec.mk](codec.mk), not a plugin or a
   caller-supplied expression. It folds the bounded array with Monkey's
   `std:seq` and a hygienic `column` template to generate access expressions,
   length and Boolean guards and record construction. Changing this logic
   requires rebuilding the tool, not changing the checker. Extending the
   metadata vocabulary still requires a host change. There is no general
   fuel meter for running untrusted generators.
3. Generator diagnostics name `codec.mk`; generated errors name
   `codec.generated.mk` and carry the schema derive frame. The output must
   be a String and pass the same entry checks as equality. The application
   still checks its combined source normally. No generator or `std:seq`
   dependency is added to the runtime entry.

There is no persistent cache. The header records the format version and
SHA-256 of the exact schema and generator bytes. For external reuse, key
on **both hashes, export name, version and pinned toolchain revision**
(including the bridge and embedded modules). Regenerate and compare bytes
in CI; invalidate on any input change, including private edits. The header
is provenance, not authentication or automatic stale-output detection.
The checker alone cannot detect stale wire order. Pin `schema.mk` through
build and execution. A checker hook could share more state, but would have
to manage re-entry, dependency invalidation, diagnostics and generator cost
in editor and REPL sessions. Keep the explicit step instead.

### Measured alternatives

`GOMAXPROCS=3 go test -count=1 -p=1 -bench=Codec -benchmem -benchtime=500ms ./src/derive ./cmd/monkey-codec`
on the same machine as above, one sample for the three-field Packet:

| Build path | µs/op | allocated B/op |
| --- | ---: | ---: |
| Test-only Go emitter, inspect and check | 115 | 242504 |
| Monkey emitter, inspect and check | 613 | 1085208 |
| External tool, fresh in-memory stdin/stdout | 647 | 1086314 |
| Reuse generated source, fresh check only | 104 | 214501 |

Go and Monkey emit byte-identical 540-byte entries, including provenance.
The command runs the same Monkey implementation; its benchmark excludes
process startup, Go compilation and disk I/O. Reuse excludes regeneration,
not checking. Runtime benchmarks exclude generation but include a fresh
session, check, backend preparation and 128 verified roundtrips. Generated
vs handwritten: 495 vs 454 µs/batch in the interpreter, 348 vs 354 µs in
the VM. Small differences are not evidence of a speedup.

The Go reference is 32 lines, the Monkey generator 34 plus 53 lines of Go
for the adapter and provenance, and the external driver another 37 (`wc -l`,
including blanks). For this small codec Go alone is cheaper. Monkey keeps
wire rules next to the target language; an external artifact makes those
rules reviewable and lets repeated builds skip generator execution, at the
cost of an explicit stale-file check. No automatic derive, arbitrary
compile-time I/O, user generator loading or compiler self-hosting is added.
