# Experimental LLVM ORC PoC (#218)

Install LLVM with `lli --jit-kind=orc` support. The optional Go API consumes
the same checked bytecode as the VM. The normal build has no LLVM dependency.
[The AOT experiment](AOT.md) also links this IR into standalone executables.

```go
checked := engine.AnalyzeTypes("sample.mk", "fn twice(x:i64)->i64{x*2};twice(21)")
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
value, err := jit.Run(ctx, "", checked) // finds lli on PATH
```

The bounded subset (2048 instructions) includes i64, Bool, Unit, arithmetic,
comparisons, short circuit, branches, mutable locals, while, for-in over
range(stop), range(start, stop), early returns and eager capture-free scalar functions.
Forward joins retain only definitely initialized locals. A back edge must
preserve known locals and the exact operand stack. Each call resolves
to one static function. LLVM receives i64 slots, no Monkey heap pointers,
GC roots or host capabilities. Capturing closures, recursion via captured
names, lazy parameters, generics, boxed values, arbitrary builtins, I/O,
`break`, `continue` and `defer` are rejected before JIT or AOT code generation.
There is no fallback.
Checked overflow and signed division/remainder faults return an error
class with the operator location. Full interpreter call traces are outside
this scalar protocol. Supply a deadline for nonterminating loops.
Use a trusted LLVM installation. The child process is not a sandbox.

## Measurement

Apple M4 Pro, Darwin 27.2.0 arm64, Go 1.27.5, LLVM 23.1.7, revision
`fbcba72`. Five samples per timing, medians with observed ranges.
All three engines computed 499500 for the same sum function over 0…999.
Input analysis is excluded. The interpreter and VM execute prepared
programs with fresh state. VM timing includes validation. Lowering starts
with bytecode. The process path includes bytecode compilation, IR,
temporary file, spawn, ORC and output decoding.

| Operation | Median µs | Range µs | Go B/op |
| --- | ---: | ---: | ---: |
| Interpreter | 285.69 | 277.20–321.09 | 610280 |
| VM | 97.46 | 96.48–101.10 | 24816 |
| Lower to LLVM IR | 14.88 | 14.57–15.34 | 16408 |
| Go Run with fresh lli | 18546 | 18024–19150 | 80737 |
| Native runner initialization | 242.38 | 234.67–276.25 | — |
| Parse the generated IR | 172.58 | 162.46–199.00 | — |
| Add module, lookup, first execution | 2583.46 | 2551.83–2645.63 | — |
| Reuse native function, 100000 calls | 3.03 | 2.94–3.11 | — |

Use an empty working directory for the measurement outputs. From the
repository root, with the LLVM tools on PATH, run

```sh
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off MONKEY_REQUIRE_LLI=1
export MONKEY_BENCH_IR="$TMPDIR/loop.ll"
go test ./src/jit -count=1
go test ./src/jit -run '^$' -bench '^BenchmarkORC' -benchmem -cpu=1 -count=5 -benchtime=300ms
/usr/bin/time -l clang++ -O2 src/jit/testdata/repeat.cpp \
  $(llvm-config --cxxflags --ldflags --libs orcjit native irreader --system-libs) -o "$TMPDIR/repeat"
/usr/bin/time -l "$TMPDIR/repeat" "$MONKEY_BENCH_IR"
/usr/bin/time -l lli --jit-kind=orc "$MONKEY_BENCH_IR"
```

The optional C++ driver accepts only the trusted generated fixture,
checks every result and measures the cost of reusing compiled code.
The macOS time command measured median peak RSS of 37502976 bytes
for the runner and 39141376 for lli alone. The Go CLI running the same
source with the final call wrapped in print used 7749632 bytes with
`run --types` and 7307264 with `run --engine=vm`. These are separate
process peaks. Go B/op excludes LLVM allocations.

Three builds with a populated Go cache took a median 0.14 s for
`go build -o "$TMPDIR/monkey" .` (7836114 bytes, no libLLVM in
`otool -L`). The driver built in 1.25 s (61 KiB). Both it and lli
(216 KiB) require the installed LLVM shared library (162 MiB here),
plus platform dependencies. These sizes exclude headers and other tools.

## Decision

Keep the optional external PoC and defer production adoption.
The reusable kernel has promising throughput, but its timing excludes
transport, Go/native calls and compilation. The one-shot process costs
far more than a VM invocation. An in-process Go binding could reuse ORC
but adds native linking, toolchain compatibility, IR lifetime and GC
boundary obligations to distributions. A persistent external worker
would keep the Go build independent and need a protocol, cancellation
and bounded code eviction. Neither is justified by this scalar loop
alone. No default engine or binary distribution change.
