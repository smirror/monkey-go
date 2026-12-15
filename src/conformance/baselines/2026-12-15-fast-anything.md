# Local profiling with fast-anything, 2026-12-15

Compare `57a0a97` with `df6131b` using the [paired procedure](../PERFORMANCE.md#paired-investigation)
and the latter revision's benchmark fixtures on both builds. Apple M4 Pro,
macOS 27.2.1 arm64, Go 1.27.5, one Go CPU, GOGC=100, GOMEMLIMIT=off.
LLVM 23.1.7 and Z3 5.5.0 were available. No profiler or race detector
ran during the comparisons. Treat these figures as local observations only.

## Median per operation

The two values in each cell are the baseline and the optimized build.
The interval uses the third and tenth sorted paired differences over 12
pairs, alternating AB and BA. It has 96.14% coverage per row under the
independent-pairs assumption. An interval spanning zero is inconclusive.
B/op counts cumulative Go allocations. The 64×64 sum and 16×16 product
include constructing zero-filled tensors and checking shape or success.
Separate 7×7 and 24×24 mixed-sign CLI runs compared every result with
an independent integer calculation.

| Workload | ns/op | Paired time difference (ns) | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| Lex short input | 840.1 → 818.75 | -38.8 to 4.1 | 148 → 148 | 7 → 7 |
| Parse short input | 5,953.5 → 2,231 | -3,973 to -3,603 | 9,892 → 3,908 | 97 → 28 |
| Check short input | 35,037.5 → 10,621 | -25,675 to -22,975 | 32,240 → 26,808 | 254 → 232 |
| New typed session, short input | 49,625.5 → 16,083 | -35,526 to -31,364 | 60,904 → 35,408 | 499 → 317 |
| Interpreter sum, 1,000 iterations | 261,970 → 91,080 | -192,509 to -166,574 | 609,512 → 17,640 | 9,028 → 2,030 |
| VM sum, 1,000 iterations | 100,415.5 → 67,711 | -35,372 to -31,168 | 24,480 → 16,472 | 3,015 → 2,014 |
| VM compile, lazy iterator | 3,714 → 3,612.5 | -232 to 157 | 7,024 → 6,568 | 45 → 39 |
| VM execute, lazy iterator | 44,720 → 31,791.5 | -13,810 to -11,903 | 32,152 → 14,504 | 1,703 → 876 |
| Interpreter, array build and scan | 270,125.5 → 188,100.5 | -116,556 to -80,197 | 900,793 → 597,944 | 5,407 → 1,827 |
| Chunked array to tensor, 4,096 elements | 21,548 → 15,463 | -6,195 to -5,104 | 272 → 272 | 6 → 6 |
| Filled tensor, first write | 29,875.5 → 20,554 | -11,189 to -8,214 | 131,352 → 65,832 | 8 → 8 |
| i64 sum, 64×64 | 163,968.5 → 15,090.5 | -153,011 to -144,463 | 104,424 → 6,088 | 4,215 → 118 |
| i64 product, 16×16 | 321,241 → 54,268 | -276,491 to -258,685 | 89,864 → 14,584 | 8,517 → 324 |
| Matrix, transpose and multiply | 1,646.5 → 1,331.5 | -337 to -226 | 2,848 → 2,736 | 73 → 64 |
| VM REPL, 32 submissions | 1,129,767 → 809,069.5 | -418,902 to -255,902 | 1,784,837 → 1,219,394 | 14,191 → 9,593 |
| Warm module import | 17,606 → 9,894.5 | -9,795 to -6,987 | 38,536 → 21,968 | 375 → 238 |
| Bytecode to LLVM IR | 16,508 → 16,333.5 | -375 to -59 | 18,584 → 18,584 | 259 → 259 |
| SMT query generation | 7,611 → 7,740 | -290 to 446 | 12,168 → 12,168 | 181 → 181 |
| SMT script generation | 83.705 → 83.515 | -1.44 to 2.95 | 1,024 → 1,024 | 1 → 1 |
| Z3 process | 7,348,203 → 7,885,921 | -418,844 to 990,487 | 58,719 → 58,724 | 132 → 132 |

## Fresh CLI processes

Wall time and peak RSS use separate process launches with warm file
caches. The VM runs its own supported workloads. The dense tensor case
uses the checked interpreter.

| Input | Wall time (ms) | Paired difference (ms) | Peak RSS (KiB) | Paired difference (KiB) |
| --- | ---: | ---: | ---: | ---: |
| Help | 3.988 → 3.616 | -0.665 to 0.109 | 5,208 → 5,248 | -16 to 64 |
| Typed short program | 3.626 → 3.636 | -0.396 to 0.347 | 6,320 → 6,264 | -80 to 0 |
| Interpreter sum, 100,000 iterations | 29.867 → 11.969 | -18.774 to -17.172 | 11,752 → 8,000 | -3,872 to -3,680 |
| VM sum, 100,000 iterations | 13.631 → 9.655 | -4.131 to -3.479 | 9,048 → 8,112 | -992 to -848 |
| VM iterator, 4,096 values | 4.391 → 4.151 | -0.776 to 0.163 | 7,552 → 7,176 | -432 to -304 |
| Zero tensor and sum, 512×512 | 17.029 → 4.442 | -13.191 to -11.939 | 13,368 → 6,480 | -6,944 to -6,848 |

## Decisions

- The parser dispatched through per-instance maps of bound methods.
  Selecting a prefix handler by token and using the existing infix
  precedence table avoid rebuilding them. Keep right-associative assignment.
- Reuse the immutable builtin prelude. Clone the public name list, isolate
  declarations and retain the old snapshots on failed submissions. Cap
  the initial bytecode and span reservation at eight entries because
  reserving one per typed node increased bytes on some inputs.
- Two inline pointers cover common child scopes. Reuse the iteration
  binding only until a capture or a binding handle exposes its cell.
  Always using one cell would change closures and deferred arguments.
- Consume the temporary ForNext flag directly only for an adjacent
  JumpFalse with stack space available. Reuse the caller's unused stack
  tail for operands. Putting locals there as well increased the iterator
  from 18,904 to 23,320 B/op in an independent trial. Reusing a single
  cleared locals buffer across siblings reduced it to 14,504 B/op.
  Never recycle the root borrowed by module initializers.
- Share one value across filled tensor views with zero strides. Preserve
  it through reshape and materialize before an update. Accumulate i64
  sums and dot products in order, checking overflow at each operation.
  Keep boxed arrays as the default for Go hosts using Elements. Repeated
  immutable pushes still copy the prefix. A separate correctness fix
  makes axis reductions read array-backed tensors via the storage accessor.

- fast-anything 3.0.0, go run, 500,000 iterations, only
  `src/object/environment.go` replaced in the base. Nine timings per arm,
  283.27 → 179.71 ms. Verdict `inconclusive`, exact stdout.
- fast-anything 3.0.0, prebuilt CLI, 500,000 iterations, only
  `src/object/environment.go` replaced in the base. Nine timings per arm,
  137.19 → 69.90 ms. Verdict `keep`, exact stdout.

The prebuilt check ran a build and the object, evaluator and conformance
test packages. The default command had no explicit checks. For both
profiles only the disposable main returned normally on success. The
[Go adapter](https://github.com/EL4CTEO/fast-anything/blob/77167b987b3c7a76488c108a3254a2ec99c476f5/docs/languages.md)
provides function samples and workload verification. Use the paired
results above for the combined changes.


## Cross-checks and trade-offs

In a second set of 12 pairs with the starting order reversed and a
250 ms Go target, short parse and check, both 1,000-step loops, the VM
iterator, the two i64 kernels and peak RSS for the 512×512 case were
lower in every pair. Across the selected 98 metrics the intervals from
the minimum to maximum paired difference have at least 95.21% simultaneous
coverage under independent pairs. No metric increased in every pair.
For a separate 24×24 mixed-sign product and reduction the process time
went from 5.284 to 4.263 ms. The 7×7 timing was inconclusive. We found
no clear improvement in JIT startup or steady state, or in Z3 time.

The initial u8 array lowering result (+3.9%) and the 250 ms data-row
lowering result (+2.1%) did not recur in a third 12-pair test with a
500 ms target. Their respective paired intervals were −6 to +41 ns and
−85 to +116 ns. Peak RSS of short CLI checks increased by 32 KiB without
types and 48 KiB with types in that test (median of seven launches per
sample). Some small test processes also used more memory. For example,
16 repetitions of SMT serialization showed a paired RSS difference of
+64 to +112 KiB, with unchanged bytes and allocations per operation.
Process peaks include startup and fixtures.

For a filled tensor with 32,768 elements, live heap across a forced GC
dropped from 524,440 to 168 B per retained root (170 B in the isolated
process check). Differences of 2–8 B on empty or boxed views are too
small to interpret as object sizes. The main remaining allocation costs
are boxed integers during iteration and copying immutable array prefixes.
Building a regular array with 4,096 pushes still used 144,923,837 B/op.
