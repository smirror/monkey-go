# Performance measurement

The benchmark inputs are fixed source programs with exact expected output
and runtime value types. Every fixed source workload runs on both the
checked interpreter and the VM. Session measurements below identify their backend.
Do not change a workload's size or expected result silently: that changes
the baseline. No performance claim follows from adding a type or a VM opcode.

## Reproduce

Use the Go version in go.mod. The in-process benchmarks work on supported
Go platforms; fresh-process peak RSS collection requires Python 3.9+ and
/usr/bin/time on Linux (GNU) or macOS (BSD). No additional Python package is required.

```sh
go test ./src/conformance -run '^TestPerformance'
GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off go test ./src/conformance \
  -run '^TestPerformance' -bench '^BenchmarkPerformance' \
  -benchmem -cpu=1 -count=5 -benchtime=200ms

python3 scripts/performance.py --output /tmp/monkey-perf-before
# After a change, on the same machine and with identical options:
python3 scripts/performance.py --output /tmp/monkey-perf-after \
  --baseline /tmp/monkey-perf-before/measurements.json
```

The script builds a standalone CLI (build time is excluded), checks exact
process exit status/output, records wall-clock fresh-process time and
samples maximum resident set size with /usr/bin/time separately. Each process
is new; OS executable/file caches are deliberately warm. It is not a
cold-disk or machine-boot benchmark. No network or external datasets are
used. The output includes all samples, Go benchmark output, environment,
commit, workload fingerprint and a Markdown summary. CI runs the same
harness with three 100 ms Go samples and seven process samples, and
uploads these files as an artifact.

## Workloads and measured boundaries

| Workload | Fixed operation | Scope |
| --- | --- | --- |
| short | scalar branch and result 42 | typed interpreter, existing VM |
| array_literal_256 | construct 256 integers and read final element | typed interpreter, existing VM |
| arithmetic_1000 | sum 0 through 999 | both |
| divrem_1000 | sum i/7 + i%7 for 0 through 999 | both |
| vm_iterator_128 | lazy filter and collect | both |
| vm_mixed_update_128 | nested record updates | both |
| vm_enum_match_128 | enum matching | both |
| vm_dynamic_128 | dynamic dispatch | both |
| strings_200 | trim/split/length 200 times | both |
| array_build_scan_256 | value-preserving repeated push, then sum | both |
| array_u8_build_scan_128 | fixed-width array build and widening scan | both |
| array_mixed_scan_200 | union-valued array and equality | both |
| nested_updates_200 | repeated path updates, verify original unchanged | both |
| closure_lazy_200 | captured function, skipped failing lazy argument | both |
| macro | hygienic expansion and arithmetic | both |
| data_rows_300 | split rows, safe lookup, conversion, aggregate | both |
| repl_repeat | repeat a call in one prepared typed session | typed interpreter |
| module_first_import | fresh session, check and initialize module | typed interpreter |
| module_cached_import | same checked/initialized module in one session | typed interpreter |
| REPLBatch | setup and 32 calls | both |
| ModuleBatch | setup and 1 or 32 imports, exactly one source read | both |

The finite batches include session setup and check each return value. The
single-session benchmarks above them retain their original timing boundary.
For standalone sources the phases are

- fresh_typed: new engine session, parse, macro expansion, checking,
  lowering, interpreter execution and executed-state reconciliation.
- parse: lexer/parser and source locations.
- expand: fresh macro environment, declaration registration and expansion
  on a reusable parsed AST. Includes the expansion's copying.
- check: initial static state, semantic resolution and type checking.
- lower: checked interpreter AST lowering.
- interp_execute: fresh runtime environment plus evaluation of the
  previously lowered program. No REPL state reconciliation.
- vm_compile (supported cases): lower the same checked program to
  bytecode including validation.
- vm_execute: validate and execute the previously compiled bytecode with
  fresh VM state.
- vm_fresh: parse, expand, check, compile and run in one operation. This
  does not use a persistent session, so differs from fresh_typed by that
  session bookkeeping as well as the backend.

Session benchmarks include the real submission pipeline. REPL setup and
warm module initialization are outside the timed loop. The module source
read count is checked so cache speed is not measured against reloading.
Each benchmark operation is one entire fixed workload, not one primitive
instruction; ns/op, B/op and allocs/op must be interpreted accordingly.
The phase results are independent microbenchmarks, not a literal sum
whose parts exactly reproduce total latency. B/op counts total allocations
per operation, not live heap or RSS. For VM cases the exact
result and type are checked on both paths before timing.

## Interpretation and regression policy

Measure on an otherwise idle machine; do not mix race-instrumented and
normal builds. Fix Go/toolchain, CPU, GOMAXPROCS, GOGC, GOMEMLIMIT,
workload fingerprint and sample configuration. The report compares only
matching configurations and unchanged tracked source trees. Hardware and
OS identifiers cannot guarantee an equally loaded CPU. Shared CI runners
are useful for coverage and exploratory data, not reliable hard
latency gates. Compare repeated medians and ranges, then reproduce on a
stable machine. Disjoint observed ranges flag candidate changes, not a
significance test. Allocation counts and bytes are often more stable,
but changes still need an explanation. A failed workload, different value,
diagnostic or missing measurement is a CI failure; latency changes alone
are not. Establish a stable-machine history before introducing a numeric
regression threshold.

The standard and paired runners check the required Go cases in
`scripts/performance.py` and `scripts/performance_pairs.py` respectively.
Update `REQUIRED_BENCHMARKS` when adding or renaming a required case. A
missing case fails even when absent from every repetition on both sides.
Only the paired `orc_process` and `z3_process` cases depend on optional
executables; if measured, their rows must match across all runs.

To compare two existing `measurements.json` artifacts without rerunning
benchmarks, use the standalone comparator. A threshold is explicitly chosen
by the operator (percentage units); report-only is the default. Incompatible
or invalid measurements return exit 2, and an enabled threshold violation
returns exit 1. A regression must exceed the configured median change and
have disjoint observed sample ranges. A zero baseline with positive disjoint
samples is an increase regardless of percentage budget. Use thresholds only
on calibrated comparable runners, not as an unconditional hosted-CI gate.

```sh
python3 scripts/performance_compare.py BASELINE.json CURRENT.json
python3 scripts/performance_compare.py BASELINE.json CURRENT.json --budget B/op=10 --budget allocs/op=5
python3 -m unittest discover -s scripts -p 'test_performance*.py'
```

To investigate a suspected bottleneck, profile an isolated phase:

```sh
GOMAXPROCS=1 go test ./src/conformance -run '^$' \
  -bench '^BenchmarkPerformanceWorkloads/array_build_scan_256/interp_execute$' \
  -benchtime=2s -cpuprofile=/tmp/monkey-cpu.pprof \
  -memprofile=/tmp/monkey-memory.pprof -o /tmp/monkey-perf.test
go tool pprof -top /tmp/monkey-cpu.pprof
go tool pprof -top -alloc_space /tmp/monkey-memory.pprof
```

These profiles identify allocation/copy and CPU hotspots before considering
contiguous arrays, representation changes or arithmetic specialization.
Keep semantics unchanged: no mandatory user-visible manual copies or
ownership syntax. The correctness test checks both backends before timing.
A checked compile error never counts as a timing sample.

## Choosing a benchmark for a runtime change

Use the smallest workload that exercises the change, then check its effect
on a complete program. Keep the input and expected result identical across
builds. The [paired procedure](#paired-investigation) describes how to run
both versions.

| Change | Workload | What to check |
|---|---|---|
| Parser or type checker | `short` in `parse`, `check` and `fresh_typed` | Separate setup cost from execution. Session declarations must not leak into the shared prelude. |
| Loop bindings | `BenchmarkPipelineLoopScopes` and `closure_lazy_200` | Compare zero, one and 1,000 iterations. Captures and deferred arguments must keep their original bindings. |
| Dynamic calls and numeric tags | `vm_dynamic_128` and `array_u8_build_scan_128` | Check parameter types and evaluation modes as well as the resulting numeric type. |
| String splitting and builtin lookup | `strings_200`, `data_rows_300` and `BenchmarkPipelineCollectionCosts` | The row parser combines splitting, safe lookup and conversion. Compare individual operations before attributing its cost. |
| Immutable array growth | `BenchmarkRuntimeArrayStorage/large_append_4096/boxed/interp_execute` | Repeated `push` copies the prefix. Compare with `range(n).iter().collect()` only when no intermediate snapshot is observable. |
| Byte ranges | [BenchmarkByteWindowParse, Keep and Storage](baselines/byte-windows.md) | Compare header decoding on both engines and live heap after retaining one small field per input. |
| Filled tensors | `BenchmarkRuntimeArrayStorageDenseBroadcast` and `BenchmarkPipelineFilledReshape` | Measure construction and first write separately. A zero-stride view shares a scalar until a write materializes the logical elements. |

`BenchmarkPipelineCollectionCosts` runs prepared programs on both engines.
For 30 and 300 rows, compare the first eight with all rows. `split` includes
reading the field count, `int` converts a decimal string, and `callback`
uses a lazy map with the same arithmetic as `inline`. These are whole loops,
not additive estimates of primitive costs. For 16 and 1,024 elements, compare
128 replacements (`with`) or appends (`push`) with and without an observable
alias, reading both ends or summing the result. Construction is included.
Profile CPU and `alloc_space` separately; do not infer permission to mutate
a snapshot from the absence of a source-level alias. VM members that can
run callbacks or retain their arguments need a copy of the operand slice.

For VM calls, measure retained memory after a function returns, while its
caller is still running. A smaller allocation count can hide references
left in the caller's stack. Test both reuse and stack growth, and keep the
module initializer's borrowed root slots intact.

## Performance references

Update the relevant topic in place when the implementation or measurement
method changes. Keep raw samples and profiling logs in the experiment
output, not in new date-stamped repository notes. Include the compared
revisions, workload, limits and trade-offs with any published result.

Historical references: [initial CI measurements](baselines/2026-12-07.md),
[interpreter, VM, storage and integer experiments](baselines/2026-12-15.md),
and [closure lifetime and checked sessions](baselines/2026-12-16.md).

[Explicit, memoized fields](../../docs/design/lazy-value.md) compares eager decoding,
closures and iterators for full and partial reads on both engines.

[VM call traces on failure](baselines/vm-call-traces.md) compares function calls,
captures, conditional calls and an inline control on main and the performance branch.

`BenchmarkPipelineIntegerOperands` compares right-hand i64 literals with
bindings, negative inputs and branches in both engines. Run it alongside
`BenchmarkPerformanceIntegerCalls` to distinguish literal handling from
call overhead. Only a literal consumed immediately by arithmetic or a
comparison can bypass boxing. Do not share mutable integer objects across
results, collections or executions. Check `TestIntegerOperandHostIsolation`
and `TestIntegerOperandParity` when changing this path.

## Paired investigation

Start with a clean revision and a representative slow command. Choose an
unused experiment directory in WORK and a new report path in RESULTS.
Keep Go caches and temporary output on the experiment volume. Run from
the repository root with Bash. Set BASE to a trusted commit and use the
same toolchain and flags for both builds. The example overlays the new
benchmark files on both copies so older revisions run identical fixtures.

```bash
set -eu -o pipefail
mkdir -p "$WORK/tmp"
export TMPDIR="$WORK/tmp" GOCACHE="$WORK/cache" GOPATH="$WORK/go"
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off GODEBUG=
for side in before after; do
  rev="$BASE"
  if [ "$side" = after ]; then rev=HEAD; fi
  mkdir "$WORK/$side"
  git archive "$rev" | tar -x -C "$WORK/$side"
  cp src/conformance/*benchmark*_test.go src/conformance/performance_workloads_test.go "$WORK/$side/src/conformance/"
  (cd "$WORK/$side"
   go test -count=1 ./...
   go test -trimpath -c -o "$WORK/$side.test" ./src/conformance
   go build -trimpath -buildvcs=false -o "$WORK/$side.cli" .)
done
python3 scripts/performance_pairs.py "$WORK/before" "$WORK/after" "$RESULTS"
```

Check both revisions for fixture compatibility before overlaying tests.
The standard JSON comparison requires matching harness fingerprints.
Rebuild both inputs when the benchmark or measurement script changes.
Record the two commit IDs, tool versions, host and any local patch with
the report. Run the two CLIs and test binaries only from trusted builds.
The runner saves binary SHA-256s, raw output, samples and pairs.csv.
It alternates AB and BA over 12 pairs. Each Go cell runs for a target
75 ms per sample. CLI time and peak RSS use separate warm-cache launches.
The large CLI rows cover a 100,000-step loop, an iterator taking 4,096
elements and a 512×512 tensor reduction.

The CSV gives each side's median and sample variance, followed by the
median and third and tenth order statistics of the paired differences
(after minus before, in the row's units). Under independent pairs this
is a distribution-free 96.14% interval for the median difference. Treat
intervals containing zero as inconclusive. This is a per-row interval.
Recheck outliers and suspected regressions separately when surveying
many rows. Never promote a noisy timing solely on a point estimate.

The expanded suite includes lexing, checked matrix expressions, filled
tensor reshaping, dense numeric kernels, iterator and storage controls.
Loop scope cases cover zero, one and 1,000 iterations of both for and while.
Bitwise cases run the same compound assignments on i64, u8 and u128
in the interpreter and VM. Use a base with bitwise support for those rows.
The filled construction row was previously called materialized.
The JIT lower row includes bytecode compilation and IR generation.
orc_process also launches lli for every operation. For the separate loop
workload and native reuse, follow [the ORC measurement](../jit/README.md#measurement).
Run BenchmarkORC on both revisions with the same pair order. Check that
the generated loop IR matches before using the same repeat driver to
measure initialization, parsing, compilation with the first call and
100,000 calls to the compiled function. The driver excludes the Go process
boundary. jit.Run still launches one child per invocation.

SMT separates query generation, script
serialization and a Z3 invocation including serialization. Go heap metrics
exclude the LLVM and Z3 child heaps. Install lli and z3 on PATH for
these optional rows and set MONKEY_REQUIRE_LLI=1 and MONKEY_REQUIRE_Z3=1
for the corresponding correctness tests. Missing executables skip the
external benchmarks. Confirm both rows are present before reporting them.

For retained heap, keep this separate from the timed comparison. Run the
same 12-pair order. This existing fixture holds eight independent roots
across a forced GC and reports a signed heap delta per root. Interpret
small values with care. Use a fresh process for each shape as a cross-check.

```bash
"$WORK/before.test" -test.run='^$' -test.cpu=1 -test.benchtime=1x \
  -test.bench='^BenchmarkRuntimeArrayStorageRetainedViews$/^filled$'
"$WORK/after.test" -test.run='^$' -test.cpu=1 -test.benchtime=1x \
  -test.bench='^BenchmarkRuntimeArrayStorageRetainedViews$/^filled$'
```

## Optional fast-anything CLI

Version 3.0.0 uses Node 24.14+ and a platform worker. Review package
scripts, dependencies and project commands before installation. The
worker can run commands with your permissions and stores private copies,
profiles and output. Use disposable source and inputs. No credentials,
live services, MCP registration, editor or global npm installation are
needed. Keep FAST_ANYTHING_HOME outside the profiled directory.

```bash
export FAST_ANYTHING_HOME="$WORK/fast-home" npm_config_cache="$WORK/npm"
npm install --prefix "$WORK/tools" --no-audit --no-fund --ignore-scripts @el4cteo/fast-anything@3.0.0
fast="$WORK/tools/node_modules/.bin/fast-anything"
mkdir "$WORK/probe"
git archive "$BASE" | tar -x -C "$WORK/probe"
cd "$WORK/probe"
echo 'let mut sum=0; for i in range(500000) {sum+=i}; print(sum)' >loop.mk
"$fast" scan --json -- go run . run --types loop.mk
```

The Go hook defers profile flushing until main returns. The production
CLI calls os.Exit even on success, so the first scan may return
workload evidence with an empty profile. In the disposable copy only,
replace main's exit call with the following body and repeat the scan.

```go
if status := cli.Run(os.Args[1:], cli.Streams{
    In: os.Stdin, Out: os.Stdout, Err: os.Stderr,
}); status != 0 {
    os.Exit(status)
}
```

Check scan.level and scan.notes. The Go adapter profiles functions and
verifies observable workload results. It cannot replay arbitrary Go calls.
Use Go CPU and alloc_space profiles to choose a bottleneck. For example,
run `"$fast" prepare --native --focus src/object/environment.go --json`,
edit that file in the returned workspace and run
`"$fast" verify --attempt a1 --runs 9 --json` using the actual attempt ID.
go run includes launch overhead. Use the paired prebuilt binaries for
phase-level decisions. Try competing designs in separate copies and keep
only measured changes. Rerun conformance, engine parity, property and fuzz
tests before acceptance. Profile the next largest remaining cost afresh.

To exclude Go builds from the CLI comparison, put this `fast.toml` next
to `loop.mk` in another disposable source copy with the same profiling
entry point. The separate profile command lets the Go adapter instrument
the source. Use the same prepare and verify steps as above.

```toml
[[workload]]
name = "loop"
run = ["./probe.exe", "run", "--types", "loop.mk"]
warmup = 1
timeout = "30s"

[checks]
build = ["go", "build", "-trimpath", "-buildvcs=false", "-o", "probe.exe", "."]
test = ["go", "test", "-count=1", "./src/object", "./src/evaluator", "./src/conformance"]

[proof]
runs = 9
```

```bash
"$fast" scan --json --workload loop --profile-command '["go","run",".","run","--types","loop.mk"]'
```

Check that the verification result lists both checks and exact stdout.
The unconstrained `go run` experiment had no build or test checks. Neither
run instruments arbitrary state or file writes in Go. Keep the CLI
optional and avoid inputs with side effects.

## Ordered dense arithmetic (#373)

On an Apple M4 Pro, darwin/arm64, Go 1.27.5, the medians below compare
the checked interpreter at f1eea68 with the i64 accumulator change.
The timed loop includes input construction. Both existing fixtures use
zero-filled i64 tensors. They measure the kernel plus runtime overhead.
The vector fixture uses repeated nonzero elements.

| Fixture | Before ns/op | After ns/op | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| sum 64×64, axis 0 | 170364 | 24839 | 104424 | 71656 | 4215 | 119 |
| matmul 16×16 | 329211 | 38484 | 89864 | 24368 | 8517 | 328 |
| 4 transposed 8×8 products | — | 24724 | — | 19336 | — | 327 |
| vector product, 64 entries | — | 4757 | — | 9984 | — | 117 |

```sh
go test ./src/conformance -run '^$' -bench 'BenchmarkRuntimeArrayStorageDenseNumeric' -benchmem -count=5 -cpu=1 -benchtime=200ms
```

The specialized path keeps the running i64 value unboxed, preserving
the scalar multiply and add checks separately. Other element types keep
their ordered scalar operations. All storage modes use the same logical
indexing, including for transposed and broadcast views. These figures
support local specialization only. Storage defaults remain unchanged.
