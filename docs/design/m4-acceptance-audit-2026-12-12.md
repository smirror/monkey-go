# M4 acceptance audit — 2026-12-12

Reviewed the actual main tree at `5c27bb9` (all 15 main checks passed)
against #188 and the accepted Q1–Q25 decisions. Numerical operations
#401 were subsequently merged at `2003b82` (20 PR checks passed).
A merged PR or a closed issue alone is not evidence that every acceptance
condition is met. Earlier PRs #395, #398 and #399 were merged despite
quality/coverage gate failures; subsequent main regression CI is green,
but this does not retroactively turn those patch checks into successes.

| Issue | Verified implementation evidence | Remaining or explicit boundary |
| --- | --- | --- |
| #362 | #388; member_modes_test.go; checked receiver signatures and bounded lexical reconciliation | Unresolved/nonstabilizing modes diagnose; full VM parity belongs to #215 |
| #365 | #377/#382; alias migration, primitive numeric defined identity and operators | Closed but partial: nonnumeric bases, chained defined types, const, module-qualified constructors, VM/SMT |
| #366 | #383/#386; recursive nominal groups and finite inhabitance | Mixed generic/non-generic groups, forward references across groups, recursive VM/SMT |
| #367 | #384–#387; checked interpreter specialization/cache, generic receiver and conditional impl | Partial receiver specialization, multiple bounds, compiler/VM/SMT |
| #368 | #390/#400; Array/String bracket slicing, Matrix/Tensor sliceAxis, value/Ref contracts | GC-retained-root measurement added by this audit; multidimensional bracket syntax, step/assignment outside initial slice; VM/SMT separately tracked |
| #369 | #391/#396/#398; guards, nominal patterns, immutable destructuring and struct SMT | Pure guard verification in #402; stateful/unsupported control guards, mutable destructuring and recursive SMT layouts excluded from current subset |
| #370 | #392; ordered AST, eval/semantic/lowering/SMT, last wins, full string identity, canonical entries | SMT String/union keys and enumeration separately unsupported; collision test deliberately forces equal digest at key representation, not a measured FNV collision |
| #371 | #393/#399; explicit dyn packing/dispatch, mixed collections, module and invariant Ref, object-safety restrictions | VM/SMT separately unsupported; check opaque module return and exact nominal package equality |
| #372 | #394/#397; replayable lazy Iterator, short-circuit, error effects, measured full/prefix workloads | Stream is a proposal, not runtime implementation; resource ownership and cancellation still open |
| #373 | #395/#400/#401; rank/shape, zeros, indexed reads/writes, views, reductions, rank-two matmul and explicit broadcast arithmetic | Array physical storage unification, batched/vector matmul, numerical kernel optimization, retained heap and VM/SMT |
| #375 | #389; numeric parse, alias-qualified type members; #395 Tensor.zeros | User-defined associated functions/constants, defined numeric parse, first-class associated function values |
| #376 | typed mode and common frontend | Default remains unchecked; migration and parity gates not met |
| #374 | Basic eager collection API and entries/iterator/dense methods | Long-term APIs, byte conversions; low priority |
| #272/#273 | Packed/chunked/adaptive experiments, phase/workload baselines, CI | Host/FFI and retained lifetime experiments, storage selection/default, stable performance regression thresholds |
| #213–#216 | Minimal typed bytecode compiler and VM subset | HashMap, call frames/closures, range, persistent VM REPL parity and serialization |
| #235 | Proposed arithmetic specialization | Measurement and adoption decision |
| #217–#220 | Basic hygienic macros and interpreter embedding exist | Advanced macros, JIT/AOT and FFI remain separately justified proposals |

The intended next high-priority sequence is #366/#367 remaining type
semantics, #375 associated members, #376 typed-default readiness, then
VM coverage and performance work. Do not infer that every M5/M6 item must
be implemented before shipping interpreter improvements.

## Retained heap measurement

The audit benchmark retains eight independent roots per case and forces
GC before and after. The original sources become unreachable except
through the retained view. Report signed HeapAlloc delta divided by the
root count as retained-B/root. This is a process-local estimate, not RSS,
not cumulative B/op, and not an exact per-object accounting. Tiny and
empty root values are noisy. Each case creates a 32768-element source and
retains all, 3/4, 16, or 0 elements, across boxed/chunked/packed/adaptive
arrays and dense Tensor. Adaptive fixtures promote through three updates.
The existing array-storage workflow runs three repetitions; do not gate CI
on absolute retained-byte values without stable variance measurements.

Reproduction:
```sh
go test ./src/conformance -run '^$' -bench '^BenchmarkRuntimeArrayStorageRetainedViews' -benchmem -count=3 -cpu=1 -benchtime=100ms
```
