# VM call traces on failure (#525)

Keep the return PC and a flag on the active call frame; resolve the name
and span only on failure. This saves **one allocation and 80 bytes per
traced call** on this host. The branch with 500 calls saves exactly half
as much as the two 1,000-call cases. Adopt this independently of local
buffer reuse: no new cache, lifetime rule or bytecode instruction is needed.
The tradeoff is a name lookup per traced frame on error, not measured here.

## Comparison

Each row compares the same base with and without this change. Do not
compare absolute times across bases. Both use the same benchmark.

- `main`: `fbf89d650ab1c51ebf043a3747dc69def2b022d2`, with only the trace
  change applied for the candidate. Keep main's `macroFrames` calls in
  place, replacing only the `caller.trace` check and frame append in
  `tracedFailure` with `caller.traced` and `m.callSite(caller)`.
- `perf`: `bca602939a5a89f6e1345ca3d6ec3f5e1549ed43`, already reusing
  local buffers. Candidate is the working-tree change to `src/vm/{functions,module,vm}.go`
  (stable Git patch ID `3e47d2bbb0f7d68ccf38e6062f3515c56d6198ff`, not a commit).

Times are medians [min, max] over 12 pairs. The last time column gives the
96.14% paired interval for the difference (after minus before), not a
ratio of medians. Memory columns show before → after; all repetitions
agreed on each allocation metric.

| Base / case | Before µs | After µs | Paired Δ µs | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| main / inline | 94.74 [93.43, 95.95] | 94.42 [92.07, 114.44] | [-1.38, 0.36] | 32504 → 32504 | 4016 → 4016 |
| main / function | 221.88 [217.55, 234.49] | 191.65 [180.10, 205.87] | [-39.73, -28.33] | 176744 → 96744 | 8020 → 7020 |
| main / capture | 228.09 [220.28, 244.32] | 204.23 [190.22, 208.88] | [-30.06, -22.37] | 184792 → 104792 | 7023 → 6023 |
| main / branch | 275.10 [266.36, 280.79] | 262.96 [254.01, 268.93] | [-13.60, -9.39] | 128768 → 88768 | 9023 → 8523 |
| perf / inline | 73.59 [68.12, 76.87] | 70.98 [69.07, 76.97] | [-3.64, 0.82] | 24480 → 24480 | 3015 → 3015 |
| perf / function | 182.30 [175.58, 195.82] | 134.05 [129.94, 147.22] | [-55.87, -41.14] | 104688 → 24688 | 4019 → 3019 |
| perf / capture | 179.10 [173.98, 201.87] | 126.47 [121.06, 139.70] | [-59.21, -48.44] | 96752 → 16752 | 3022 → 2022 |
| perf / branch | 226.63 [221.35, 245.58] | 194.60 [191.78, 218.55] | [-33.16, -24.16] | 88712 → 48712 | 6522 → 6022 |

No clear wall-time change for the inline control or CLI launches: all
those paired intervals include zero. Peak RSS is from separate launches,
not cumulative allocated bytes.

| Base / CLI | Before ms | After ms | Paired Δ ms | Before KiB | After KiB |
|---|---:|---:|---:|---:|---:|
| main / short | 3.841 [3.544, 4.708] | 4.111 [3.569, 5.805] | [-0.247, 0.866] | 5816 [5792, 5968] | 5832 [5792, 5936] |
| main / VM short | 3.914 [3.680, 4.704] | 3.936 [3.505, 4.646] | [-0.468, 0.602] | 6288 [6288, 6432] | 6320 [6272, 6384] |
| main / VM calls | 4.275 [3.505, 5.263] | 3.958 [3.571, 5.074] | [-0.607, 0.337] | 6800 [6768, 6880] | 6688 [6672, 6800] |
| perf / short | 4.311 [3.997, 4.846] | 4.346 [3.882, 5.037] | [-0.313, 0.383] | 5304 [5264, 5424] | 5320 [5312, 5440] |
| perf / VM short | 4.379 [4.012, 5.179] | 4.297 [3.940, 4.994] | [-0.261, 0.038] | 6032 [6016, 6128] | 6048 [6016, 6096] |
| perf / VM calls | 4.456 [4.126, 5.380] | 4.397 [3.807, 5.604] | [-0.617, 0.310] | 6400 [6368, 6512] | 6344 [6304, 6480] |

## Reproduction

Apple M4 Pro, macOS 27.3.1 arm64, Go 1.27.5. Follow the
[paired procedure](../PERFORMANCE.md#paired-investigation), overlaying only
`integer_calls_benchmark_test.go` on both trees. Run `go test -count=1 ./...`
and build the two prebuilt binaries per side as described there. Alternate
AB/BA, with `GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off GODEBUG=`. For each side:

```sh
"$WORK/$side.test" -test.run='^$' -test.bench='^BenchmarkPerformanceIntegerCalls$' \
  -test.cpu=1 -test.benchmem -test.benchtime=75ms
```

Each iteration runs precompiled bytecode via `vm.Run`, including validation
and fresh VM state. All four fixtures increment `x` from 0 to 1000. The
branch calls `step` only on even `i`; capture reads `n` from the outer scope.
Use `scripts/performance.py`'s `measure_cases` with one sample per side
per pair for `run short.mk`, `run --engine=vm short.mk` (`print(42)`), and
`run --engine=vm calls.mk` (below, expected output `1000`), then
`scripts/performance_pairs.py`'s `paired_summary` for each metric.

```monkey
fn step(x:i64)->i64{x+1};let mut x=0;for i in range(1000){x=step(x)};print(x)
```

## Follow-up: releasing borrowed stack slots after a return

This is a **separate comparison** after merging `fbf89d6` into `bb8d1b5`.
Both sides use the working-tree deferred traces, including macro frames.
Only the borrowed-tail clear in `machine.returnFromCall` differs: build
before with that block removed (`src/vm/functions.go` Git blob `cb24649`),
after with it (`a0c3aa9`). The before build used a Go `-overlay` for that
file. Both builds used `-trimpath -buildvcs=false`, Apple M4 Pro, macOS
27.3.1 arm64, Go 1.27.5 and the four environment overrides above.

```monkey
fn f(n:i64)->i64{(1,range(n).iter().collect());0};f(400000);print(42)
```

Compile with `engine.AnalyzeTypes` and `compiler.Compile`. In a fresh
process per sample, force `runtime.GC()` and read `runtime.MemStats.HeapAlloc`
just before `vm.RunWithOptions`, inside `Stdout.Write` at `print(42)` and
again after execution. Keep the program alive through the last reading.
Subtract the first reading. Over 12 alternating AB/BA pairs, the live heap
delta while the VM was still running fell from **11,171,440 B**
[11,171,440, 11,171,456] to **568 B** [560, 592] (median [min, max]).
After execution the median was 16 B on both sides. This measures retention,
not total allocation. `TestReturnReleasesBorrowedStack` checks the references
directly for both stack reuse and growth.

Integer calls used the same 12-pair order and 75 ms command above. Times
are medians; the interval is for the paired difference, in ns/op. All
allocation samples agreed before and after.

| Case | Before ns/op | After ns/op | Paired Δ interval | B/op both | allocs/op both |
|---|---:|---:|---:|---:|---:|
| inline | 63,804 | 64,200.5 | [-647, 1,507] | 24,496 | 3,015 |
| function | 115,044.5 | 119,631 | [2,382, 7,742] | 24,752 | 3,020 |
| capture | 109,673.5 | 112,608 | [357, 5,448] | 16,816 | 2,023 |
| branch | 177,925.5 | 178,030 | [-2,392, 4,243] | 48,776 | 6,023 |

The clear costs time: function and capture medians rose 4.0% and 2.7%;
the other intervals include zero. It clears the original spare capacity
past the result slot, not only the final callee stack length. Callers
with a much larger spare capacity may pay more than in these fixtures.

### Follow-up verification report (#525)

This is a retrospective record of the start-of-work command results and
final checks, not a preregistration. At the start, `git status -sb`,
`git rev-parse --short HEAD` and `git diff --stat` showed
`perf/monkey-fast-ready-20261215` at `bb8d1b5` (ahead 216), seven modified
files (+49/-15) and four untracked entries. `gh api repos/smirror/monkey-go/issues/comments/8085400423`
returned [the review](https://github.com/smirror/monkey-go/issues/525#issuecomment-8085400423)
with three open items: release the original borrowed stack even after
reallocation, detect missing required cases independently of the samples,
and include the integer fixture and linked report. Those match the VM
reuse code, count-only parser and two untracked conformance files below.

| Path | Initial status (changed lines) | Final status and scope |
|---|---|---|
| scripts/performance.py | M (1) | M, kept fixture fingerprint and added required cases |
| src/compiler/builtin_value_test.go | M (3) | M, unchanged by follow-up |
| src/conformance/PERFORMANCE.md | M (3) | M, kept report link and documented required cases |
| src/vm/functions.go | M (12) | M, kept deferred tracing and added tail clear |
| src/vm/module.go | M (4) | M, unchanged by follow-up |
| src/vm/module_execution_test.go | M (20) | M, unchanged by follow-up |
| src/vm/vm.go | M (21) | M, unchanged by follow-up |
| src/conformance/baselines/vm-call-traces.md | untracked | staged addition; original 75 lines retained, report appended |
| src/conformance/integer_calls_benchmark_test.go | untracked | staged addition, original 29 lines |
| scripts/performance_pairs.py | clean | M, paired case validation |
| scripts/test_performance.py | clean | M, missing/optional case tests |
| src/vm/functions_test.go | clean | M, borrowed stack test |
| .DS_Store and .pi/ | untracked | untracked, not included |

Both endpoints have the same HEAD. `git diff --cached --name-status` lists
only the two additions; M denotes unstaged changes. The original stable
patch ID for `src/vm/{functions,module,vm}.go` was
`5fc7a4e56238593d1c3753d00b987d247c6074ad`; excluding just the new
`returnFromCall` hunk gives the same ID. `go test ./src/vm -count=1 -run
'^TestReturnReleasesBorrowedStack$'` initially failed both `reuse` and
`reallocate` with `caller stack retained popped temporaries`. Both passed
after the fix, along with the module, macro and user-call trace tests.

**Isolated verification.** A Python `TemporaryDirectory` held a local
`git clone -q --local --no-checkout .` and a separate output directory.
An initial attempt to verify the clone's index failed before testing:
`--no-checkout` did not populate it. In the successful run `git read-tree
HEAD` initialized the clone's index. For each source `git ls-files -z`
path, `shutil.copy2` copied the working file into the clone, including
tracked unstaged changes. Only the two additions above were staged there.
The clone's index and actual file set outside `.git` both matched the
source list (1,324 files). This checks the tracked working tree, not a
commit or index-only export. The SHA-256 of concatenated sorted Go/Python
paths (UTF-8 path, NUL, file bytes per path) matched in both trees:
`41ed4c8f0f263947dc3a851630939b0f0955b31f84292cee87843773f4136c36`.

Commands run in that clone and captured results (nonzero exit fails the check):

```text
go test -count=1 ./...
exit 0; ok: monkey-lsp,arraystore,ast,builtin,bytecode,cli,compiler,conformance,consteval,diagnostic,embedding,engine,evaluator,fileio,fixedint,formatter,jit,lexer,literalfit,lsp,methods,object,parser,programio,repl,semantic,sequence,token,typecheck,types,verify,vm,vmrepl
go vet ./...
exit 0; output bytes: 0
python3 -B -m unittest discover -s scripts -p 'test_performance*.py'
exit 0; Ran 13 tests in 0.019s; OK
python3 -B scripts/performance.py --output "$TMPDIR/perf" --repeats 3 --process-samples 3 --benchtime 1x
exit 0; measurements.json: 493 metrics, 3 samples each, CLI 22, IntegerCalls 12
workload_sha256 fe939b9bb40d14a213d3c38922fefbeed9af621edbcf79e3b541ebed39f01ec3
cleanup True
```

The 1x run checks completeness, not latency. Separately, a one-iteration
run with `performance_pairs.BENCH` covered all 157 standard and 249 paired
required cases, plus `BenchmarkPipelineSMT/z3_process`; `lli` was absent.
Removing the `IntegerCalls/capture` lines produced `missing required
benchmarks: BenchmarkPerformanceIntegerCalls/capture` in both parsers.

## Small calls after merging `18d3f86`

Keep the borrowed-stack cleanup on both sides. Compare `41e3929` with
only `src/vm/functions.go` changed (Git blobs `a0c3aa9` → `0e83922`).
Move a sole argument directly into its local slot and clear single-slot
slices with a nil assignment. Larger slices still use bulk clearing. In
particular, do not limit cleanup to the length of the callee's final stack.
`TestSingleArgumentReleasesStackAndLocal` checks the argument, result and
both cleared slots; the existing tests also cover stack growth.

Use the same machine, environment, prebuilt flags, 75 ms integer-call
command and 12 AB/BA pairs as above. The before build overlays the merged
`functions.go` on the candidate tree. Compare only within this run, not
against absolute times in earlier tables. Times are medians [min, max];
intervals are for paired differences. Allocation metrics were identical
across all runs on both sides.

| Case | Before ns/op | After ns/op | Paired Δ interval (ns/op) | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| inline | 70,995 [69,136, 75,653] | 70,936.5 [69,439, 91,173] | [-1,995, 2,805] | 24,496 | 3,015 |
| function | 134,245 [129,750, 138,310] | 118,732.5 [115,648, 126,220] | [-17,782, -10,832] | 24,752 | 3,020 |
| capture | 123,516.5 [120,422, 126,830] | 117,313.5 [112,107, 120,679] | [-9,020, -4,086] | 16,816 | 2,023 |
| branch | 195,828.5 [189,021, 203,734] | 191,696 [183,473, 198,821] | [-8,289, 499] | 48,776 | 6,023 |

Function and capture medians fell 11.6% and 5.0%. Inline and branch
intervals include zero. The 400,000-element probe above measured 560 B
[560, 576] during `print` and 16 B [16, 16] after execution on both sides.

A separate VM microcheck repeatedly pushed a closure and one integer onto
an empty preallocated stack, called `callValue(1)`, pushed local 0 and
returned via `returnFromCall` (one slot, no captures). Over 12 pairs the
median fell from 27.04 to 21.40 ns/op at capacity 2, and from 303.95 to
298.75 ns/op at capacity 4,096, with no allocations. The large-capacity
case still pays for clearing the entire borrowed tail.
