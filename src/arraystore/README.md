# Array storage experiment (#272)

The package compares two immutable storage strategies with no change to
production Array or to the source grammar.

- Flat copies the contiguous sequence on push or replacement, as the
  existing value-semantic boxed Array operations do.
- Chunked uses a directory of immutable 64-element blocks. An update
  copies the directory and one block; append copies the directory and
  at most the partial tail. Complete untouched blocks remain shared.
  This is not a tree: the directory copy is still O(n/64).
- Each is instantiated with Object (boxed), i64, u8, f32 and f64. Raw
  primitive slices are GC-managed, with no unsafe, per-element type
  tag, explicit reference count or ownership syntax.

Compare 16, 256 and 4096 elements, with the same input and result for
flat/chunked within each representation: construction from prebuilt
values, repeated push, sequential scan, independent snapshot update,
and materialization of a fresh boxed slice for host APIs. Boxed input
objects are preallocated before timing. These are storage microbenchmarks,
not end-to-end interpreter results; raw scans do not include arithmetic
dispatch or boxing of every read. The u8 fixture cycles within [0,127],
and f32/f64 use exactly representable integer values. No speedup is
assumed across numeric widths. Allocation bytes include headers and
allocator rounding, not just retained bytes per element.

```sh
go test ./src/arraystore
GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off go test ./src/arraystore \
  -bench '^BenchmarkArrayStorage' -benchmem -count=3 -cpu=1 -benchtime=50ms
```

The tests verify snapshot independence, negative and out-of-range indices,
multiple block boundaries, exact numeric representation (including
float signed zero and subnormal bits), and identity of embedded closures. The GC owns all slices. Shallow sharing of immutable values or
closure identities is intentional; no host-visible slice aliases
are created by the storage API.

## Integration gate

The initial goal is a measured comparison, not a production representation
switch. The current Array exposes Elements to Go hosts. Before integrating,
choose a representation-independent accessor boundary and measure end-to-end
boxing, iteration, equality, mutation, and host conversion costs against
the existing #273 baselines. Choose a small-array policy if chunk overhead
outweighs copy savings; do not replace a flat representation solely because
large append workloads improve. Heterogeneous arrays must retain their
original values and types, and packed widths must not coerce or narrow
values. HashMap/Matrix/Record storage and VM/FFI integration remain separate
follow-up work.

## Initial results

See [the measured baseline](BASELINE.md) for all 150 conditions, environment,
raw measurements link and the integration decision.

## Runtime access boundary

The production boxed Array now exposes Len, At (signed indices), Push, With,
Tail and CopyElements. The latter produces independent shallow boxed storage
for host and bulk operations; closure identity is retained. Core
lookup, iteration, equality, append, nested updates and collection builtins
use these boundaries. The public Elements field still works for existing
Go hosts, and the runtime representation remains boxed. Do not switch it to
packed or chunked storage until remaining direct accesses and external host
compatibility are addressed and the #336 workloads are rerun. This refactor
alone does not claim a speedup.

## Opt-in interpreter integration

The default boxed Array and its public Elements field remain unchanged.
Go hosts may explicitly choose engine.Options.ExperimentalArrayStorage
(object.ChunkedArrays, object.PackedArrays or object.AdaptiveArrays). Experimental arrays expose
the logical contents through Len, At, Iterator and CopyElements; Elements may be
nil and must not be read or written. This is an explicitly opt-in host
contract, not a silent migration of existing callers. Scalar host object
pointer identity is not preserved when packing; exact value/type/bits and
closure identity are preserved. No CLI or VM mode has been changed.

Both experimental policies retain small flat stores and switch to
64-element immutable chunks when length exceeds 64. Packed mode additionally
stores homogeneous i64, u8, f32 and f64 as primitive values. Mismatched
writes or appends fall back to boxed storage without numeric conversion.
Array literals and their derived push/update/map/filter/sort/rest/reverse
values carry the policy; other builtins may still create ordinary boxed
arrays. Compare complete checked interpreter workloads with the original
boxed path in the same CI job (runtime-bench.txt). The cutoff is an
experimental candidate, not a selected production threshold. Do not
enable by default before reviewing allocation, read-boxing and host costs.

## Adaptive promotion experiment

The fourth opt-in mode, `object.AdaptiveArrays`, starts all literals
and rebuilt arrays with their original boxed slots. Small arrays keep
those slots even on repeated updates. Promote only when a resulting
snapshot has at least 128 elements and its update lineage has at least
three writes/appends; the counters are immutable per value. A large
read-only literal or one-off update therefore does not incur packing.
A promoted homogeneous numeric array uses the same primitive chunk
storage as PackedArrays; mixed/nonpackable values use boxed chunks.
A mixed write to a packed array falls back without narrowing values.
Bulk transformations reset the lineage. No global or alias-shared
mutable profile, unsafe pointers, source syntax, or default policy change.

Experimental callers must use the accessors regardless of whether
`Elements` is currently present: it can disappear after promotion.
Use `CopyElements` at the host boundary. Promotion can change scalar
box identity; closure identity is preserved. The default boxed
host contract is unchanged.

The Performance job now compares all four modes, retaining the #336
fixtures unchanged and adding large append, literal scan, one-off
update, repeated snapshot update, cross-function update and explicit
host materialization workloads. Run locally with:

```sh
GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off go test ./src/conformance \
  -run '^TestExperimentalArray' -bench '^BenchmarkRuntimeArrayStorage' \
  -benchmem -count=3 -cpu=1 -benchtime=100ms
```

This is a candidate threshold policy. Select or refine it only after
comparing same-job timings and allocations; do not treat all arrays
as accelerated based on append-only measurements.

See [adaptive runtime measurements](ADAPTIVE-2026-12-08.md) for the complete same-job results and decision.

## Host materialization experiment

Boxed chunks copy their existing slots in blocks. Packed i64/u8/f32/f64
materialization now constructs batches of fresh scalar boxes (at most 64
per slab) and one independent interface slice, rather than allocating a
new box separately at every index. Slab elements have distinct addresses;
packed values are still snapshots and host writes cannot change the source
or another materialization. Boxed payloads retain their
original shallow identities. Retaining one scalar box can retain a slab,
not the entire array; this is a deliberate allocation/retention tradeoff.
Slice views also materialize only their selected range in bounded scalar
slabs. Experimental `Tail` reuses the immutable, retention-bounded slice
path rather than materializing the entire source. Single-element At and
the default boxed Elements contract are unchanged.
The Performance job measures the previous per-index materialization
against bulk copy in the same process across all four packed primitive
widths and boxed chunks at 16, 256 and 4096 elements. The original
end-to-end fixtures still run; no default policy is enabled.

[Updated nested, host and retained-heap measurements](../conformance/baselines/2026-12-15.md#storage-272) include the decision for the bytecode and Go host boundaries.
