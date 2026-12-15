# Performance measurement

The benchmark inputs are fixed source programs with exact expected output
and runtime value types. Every fixed source workload runs on both the
checked interpreter and the VM. Session measurements below identify their backend.
Do not change a workload's size or expected result silently: that changes
the baseline. No performance claim follows from adding a type or a VM opcode.

## Reproduce

Use the Go version in go.mod. The in-process benchmarks work on supported
Go platforms; fresh-process peak RSS collection currently requires Linux,
Python 3 and GNU /usr/bin/time. No additional Python package is required.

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
samples maximum resident set size with GNU time separately. Each process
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

## Recorded baseline

[Initial CI measurements (2026-12-07)](baselines/2026-12-07.md) preserve the
measured environment, all observed medians/ranges, artifact and initial
bottleneck hypotheses. Use a stable-machine rerun for optimization decisions.

[Interpreter, VM, storage and integer experiments (2026-12-15)](baselines/2026-12-15.md) cover the expanded fixtures and adoption decisions.

[Closure lifetime and checked sessions (2026-12-16)](baselines/2026-12-16.md) compares live heap with allocation traffic.

### Ordered dense arithmetic (#373)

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
