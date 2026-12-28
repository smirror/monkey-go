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
