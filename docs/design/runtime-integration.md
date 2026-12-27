# Integrated measurement for #525

These are measurements of the **combined builds**, not a sum of estimates
from [#581](https://github.com/smirror/monkey-go/pull/581),
[#582](https://github.com/smirror/monkey-go/pull/582) and
[#583](https://github.com/smirror/monkey-go/pull/583). Use `d9c720f` as
A (immediately before those merges, including #580), `76238df` as B
(all three merged) and `664cfcb` as C (the main snapshot for #609).
B vs A isolates the integration. C has other changes; do not attribute
its differences to these three PRs alone.

Apple M4 Pro, macOS 27.3.1 arm64, Go 1.27.5. Extract each revision with
`git archive`. For A only, add the two absent benchmark fixtures
`src/conformance/{collection_costs,integer_operands_benchmark}_test.go`
from B; do not change production sources. Build once in each tree:

```sh
go test -c -o bench ./src/conformance
go build -o mk .
printf 'print(42)\n' > short.mk
```

Run the two commands below in each tree in alternating ABC/CBA order for
five rounds (82 cases per build, 25 iterations per sample). The harness
checks results, measures prepared programs and includes the integer
negative/branch and function/capture controls. Collection cases exercise
30/300 rows, 8 vs all items, split, conversion and callbacks, and updates
or pushes with 16/1024 elements, with/without aliases, ends vs full scan.

```sh
./bench -test.run='^$' -test.bench='^Benchmark(Pipeline(IntegerOperands|CollectionCosts)|PerformanceIntegerCalls)$' -test.benchtime=25x -test.benchmem
./bench -test.run='^$' -test.bench='^BenchmarkPerformanceWorkloads$/(data_rows_300|nested_updates_200|arithmetic_1000)$/(interp_execute|vm_execute)$' -test.benchtime=25x -test.benchmem
```

Selected medians [min–max] in µs/op; median B/op and allocs/op after the
semicolon. I = typed interpreter; V = VM. No fixed CI timing threshold.

| Case | A | B | C |
|---|---|---|---|
| literals I | 178.85 [172.70–184.12]; 50625/6043 | 149.28 [146.81–153.57]; 34624/4043 | 150.61 [140.25–153.92]; 34624/4043 |
| literals V | 117.64 [112.64–119.02]; 48504/6016 | 88.75 [85.33–95.00]; 32504/4016 | 89.11 [86.96–91.12]; 32504/4016 |
| bindings I | 195.85 [188.11–207.45]; 34696/4047 | 196.49 [195.75–205.09]; 34696/4047 | 199.72 [198.56–201.07]; 34696/4047 |
| bindings V | 105.32 [104.32–106.60]; 32552/4018 | 105.25 [102.84–108.47]; 32552/4018 | 104.26 [103.61–106.56]; 32552/4018 |
| function V | 100.58 [98.56–106.79]; 24752/3020 | 86.11 [85.69–86.83]; 16752/2020 | 85.78 [85.08–88.03]; 16752/2020 |
| capture V | 101.29 [97.38–109.58]; 16816/2023 | 98.36 [97.32–99.35]; 16816/2023 | 97.65 [96.37–98.04]; 16816/2023 |
| branch V | 173.99 [167.38–176.64]; 48779/6023 | 115.86 [114.09–118.86]; 24776/3023 | 116.45 [115.52–117.48]; 24776/3023 |
| data_rows_300 I | 211.10 [200.54–223.06]; 171725/7051 | 214.52 [213.82–215.03]; 142880/5249 | 175.88 [169.38–188.85]; 138073/4949 |
| data_rows_300 V | 104.80 [101.13–112.16]; 104098/4427 | 98.88 [96.21–103.34]; 75298/3527 | 103.50 [101.22–105.36]; 75298/3527 |
| callback/300/8 I | 3.68 [3.62–4.39]; 4512/118 | 3.49 [3.20–3.83]; 4384/106 | 3.86 [3.62–4.27]; 4384/106 |
| callback/300/8 V | 2.55 [2.37–2.75]; 1416/73 | 2.56 [2.23–2.90]; 1352/65 | 2.41 [2.36–2.52]; 1352/65 |
| with/1024/alias_true/all I | 450.56 [437.71–465.30]; 2455978/3145 | 474.85 [406.44–484.18]; 2414598/3130 | 453.31 [408.19–460.93]; 2414587/3130 |
| with/1024/alias_true/all V | 415.02 [376.72–431.15]; 2480241/4134 | 393.27 [369.10–444.54]; 2480177/4132 | 417.02 [379.39–426.36]; 2480169/4132 |

## CLI and decision

Warm up `./mk run --types short.mk` and `./mk run --engine=vm short.mk`
once. Alternate the three builds for 15 rounds per mode. Measure subprocess
wall time with Python `time.perf_counter_ns()` including stdout capture,
assert `42`, then repeat under `/usr/bin/time -l` for maximum resident set
size (bytes divided by 1024). Medians [min–max]:

| Metric | A | B | C |
|---|---|---|---|
| I ms | 4.15 [3.72–4.59] | 4.17 [3.83–4.43] | 4.20 [3.77–4.73] |
| V ms | 4.10 [3.72–4.79] | 4.02 [3.65–4.40] | 4.04 [3.70–4.60] |
| I KiB | 6768 [6672–6912] | 6752 [6624–6864] | 6848 [6736–6976] |
| V KiB | 6896 [6752–7008] | 6720 [6672–6832] | 6832 [6688–6960] |

Recommend closing #525 after review. Retain the narrow immediate-operand
and synchronous argument optimizations: the literal benchmark saves 2,000
allocations per 1,000 iterations on each engine; the row parser saves
1,802/900 allocations. The variable and capture controls show no allocation
change. Interpreter row time did **not** improve in B, and large aliased
updates remain expensive. Overlapping ranges do not support a general
startup, memory or array speedup claim. Do not generalize to shared mutable
integers or borrow escaping arguments; #582 is maintenance, not a separate
speedup. No caller-side copies or extra annotations are required.

Recheck with `go test -count=1 ./src/conformance ./src/compiler ./src/vm`:
`TestIntegerOperandHostIsolation`, `TestIntegerOperandDiagnostics`,
`TestCollectionCallOrder` and the checked pair harness cover retained values,
negative arithmetic, traps, source positions, order and effects. See the
[performance protocol](https://github.com/smirror/monkey-go/blob/664cfcb/src/conformance/PERFORMANCE.md) for longer investigations.
