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
float signed zero and subnormal bits), and identity of embedded Ref
cells. The GC owns all slices. Shallow sharing of immutable values or
explicit Ref identities is intentional; no host-visible slice aliases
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
for host and bulk operations; explicit reference identity is retained. Core
lookup, iteration, equality, append, nested updates and collection builtins
use these boundaries. The public Elements field still works for existing
Go hosts, and the runtime representation remains boxed. Do not switch it to
packed or chunked storage until remaining direct accesses and external host
compatibility are addressed and the #336 workloads are rerun. This refactor
alone does not claim a speedup.
