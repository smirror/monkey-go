# Explicit, memoized fields (#606)

**Decision: keep the closure recipe; do not add a built-in `Lazy<T>` or a
standard module yet.** A checked Monkey function can already share a single
computation across copies of a field. When the whole input is needed, map
once. When the required prefix is known, collect just that prefix once.
Neither case needs a cache per field. Use the prototype for independent
fields whose access order is not known when the record is constructed.

## Prototype and contract

Copy [lazy_value.mk](../../src/conformance/testdata/lazy_value.mk) next to
`main.mk` in a dedicated directory. Run `monkey run --types --module-root . main.mk`
or `monkey run --engine=vm --module-root . main.mk` there:

```monkey
let lib = import("lazy_value.mk")
let raw = "42"
let force = lib.delay(fn() { i64.parse(raw) })
let alias = force
print((force(), alias())) // (Ok(42), Ok(42))
```

The analogue of `Lazy<T>` is a `fn() -> Result<T, String>` returned by
`delay<T>`. Calling it **is** the explicit force operation. Only pass
in-memory, deterministic computations with expected failures returned as
`Err`; reserve `lazy_busy` for the library. Read external data before
construction. This is a caller restriction, not a purity checker or sandbox.
The argument is evaluated eagerly to a function; constructing, copying,
inspecting or discarding that function never invokes its body. There is no
new implicit I/O, field access rule or change to eager evaluation.

- Each `delay` allocates a private mutable `Option<Result<T, String>>`.
  Copies (including copies of a record containing it) share the cell. Two
  calls to `delay` with the same function do not. Captures are lexical:
  changes to a captured mutable cell before the first force are visible;
  later assignments do not invalidate the result. There is no deep freeze
  of values such as closures returned inside `Ok`.
- On `None`, store `Some(Err("lazy_busy"))` **before** calling the producer.
  Re-entry, including A → B → A, returns that error without recursion.
  Replace the marker with whatever the outer call returns, including a
  handled fallback or a propagated error. Both `Ok` and `Err` are cached,
  not retried. Retry would repeat work on malformed input and could observe
  changed captures. Construct a new value to try again.
- A runtime diagnostic is not a `Result`. It interrupts the first force
  with its normal location and call stack. There is no catch/finally here:
  an interrupted cell keeps the busy marker. A later REPL force returns
  `Err(lazy_busy)`, not the original diagnostic. This is not a thread-safe
  once primitive; sessions execute serially.
- The generic module requires checking. Even the inline definition is
  rejected by the unchecked interpreter (`type annotations require static
  checking`); there is no unchecked cache primitive. The SMT encoder rejects
  first-class closures rather than treating force as a pure read. A `const`
  initializer cannot call `delay`. Runtime memoization does not extend
  [constant evaluation](../reference/constants.md) or require a compiler to
  partially evaluate a producer, even one with constant inputs.

[Parity tests](../../src/conformance/lazy_value_test.go) use counters as
instrumentation. A copied record decodes `[42]` via `std:json` once, with
no output. An unused failing body is skipped. In a shared counter test,
`twice(lazy x)` observes `(1, 2)`, two traversals of the same Iterator
produce `[3]` then `[4]`, and two forces produce `Ok(5)` twice. The checked
interpreter and VM REPLs also agree byte-for-byte on output and diagnostics
across submissions, including cached parse failure, self-entry and division
by zero with the producer and force frames. No engine code changes are needed.

## Measurement

Baseline `664cfcb09c1bdf1970952527c2719255f88b9280` plus the linked
[benchmark](../../src/conformance/lazy_value_benchmark_test.go) and prototype.
Apple M4 Pro, macOS 27.3.1 arm64, Go 1.27.5. From the repository root:

```sh
GOMAXPROCS=3 GOGC=100 GOMEMLIMIT=off go test ./src/conformance \
  -run '^TestLazyValue' -bench '^BenchmarkLazyValue$' \
  -benchmem -count=5 -benchtime=200ms
```

One operation builds an array of 64 string literals and reads the first
**N** rows twice. Decoding splits a row, parses 16 decimal
i64s (`row index,1,…,15`) and sums them. Both engines check the resulting
checksum (19392 for N=64, 1976 for N=8). `eager` maps all 64 once; `thunk`
stores ordinary closures and decodes 2N times; `memo` stores the prototype
and decodes N times; `iterator` maps on each traversal (2N); `prefix`
collects `take(N)` once (N). Only `prefix` need not keep the rest available.

The timer includes fresh runtime state, field construction and both passes,
not parsing Monkey, checking, lowering or compilation. VM execution includes
bytecode validation. Columns are independent medians of five runs, with
observed min–max for time. B/op is allocation traffic. Outside timing,
`liveHeapPerRoot` measures the post-GC `HeapAlloc` delta for 32 fresh
returned `(checksum, fields)` pairs divided by 32. This estimates additional
live bytes, not peak RSS; code and literal storage may be shared. Other jobs
were running, so times are exploratory, not regression thresholds.

| N/strategy/engine | ns/op (range) | B/op | allocs/op | retained B/root |
| --- | ---: | ---: | ---: | ---: |
| 64/eager/interp | 237322 (236621–246866) | 127330 | 5704 | 3829 |
| 64/eager/vm | 261535 (257024–265083) | 135234 | 7283 | 3829 |
| 64/thunk/interp | 512183 (506501–528094) | 289609 | 11404 | 43538 |
| 64/thunk/vm | 491363 (487870–493627) | 270701 | 14263 | 10597 |
| 64/memo/interp | 410632 (393642–412894) | 286461 | 8200 | 102181 |
| 64/memo/vm | 312429 (303902–319556) | 174057 | 8706 | 23912 |
| 64/iterator/interp | 438399 (432817–441741) | 234695 | 10769 | 4160 |
| 64/iterator/vm | 487981 (482431–491733) | 253754 | 14007 | 4357 |
| 64/prefix/interp | 242397 (237908–246538) | 126249 | 5718 | 3829 |
| 64/prefix/vm | 261166 (257510–265097) | 134041 | 7292 | 3829 |
| 8/eager/interp | 211628 (210257–213048) | 119007 | 5256 | 3832 |
| 8/eager/vm | 241270 (239558–241849) | 130497 | 6947 | 3829 |
| 8/thunk/interp | 77073 (74858–82111) | 80555 | 1996 | 43541 |
| 8/thunk/vm | 69373 (68530–69724) | 49102 | 2167 | 10597 |
| 8/memo/interp | 94805 (89080–97067) | 143270 | 2320 | 99944 |
| 8/memo/vm | 58390 (58139–59129) | 49239 | 1818 | 21666 |
| 8/iterator/interp | 60076 (58796–61963) | 34860 | 1473 | 4157 |
| 8/iterator/vm | 63886 (62900–64594) | 37789 | 1911 | 4351 |
| 8/prefix/interp | 33479 (32938–34717) | 21274 | 843 | 562 |
| 8/prefix/vm | 36898 (36063–37284) | 22795 | 1073 | 559 |

With all rows used, memo beats recomputation but costs more than eager
mapping on both engines. At 8/64 it saves time over eager, but even loses
to plain thunks on the interpreter and allocates more bytes than eager there.
Collecting the known prefix beats memo on both time and space at 8/64.
The closure retains its producer and captures even after success. Literal
inputs and small integer results do not predict the cost of retaining large
buffers, sparse random reads, more passes or real JSON payloads.

A nominal type could distinguish cached from uncached functions, release
captures on completion and separate busy, poisoned and domain errors. It
would need shared identity, unwinding rules and matching support in both
engines. We did not measure such a native implementation. Revisit it if
independent repeated field access in real workloads justifies those costs,
or callers need guarantees beyond this restricted recipe.
