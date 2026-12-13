# Dense Matrix and Tensor

> **Planned type-family migration ([#465](https://github.com/smirror/monkey-go/issues/465)).**
> The current implementation still exposes three distinct types. The agreed
> direction is to make Tensor the underlying family, with Array as its
> rank-one specialization and Matrix as its rank-two specialization.
> The following target contract is not yet implemented.

## Tensor-first type family (design target)

The names Array and Matrix remain useful for common ranks. They must
denote the same types as the corresponding fixed-rank Tensor applications,
not independent nominal wrappers. The concrete notation below is a
proposal, subject to the rank descriptor and parser design:

```text
Tensor[T, 1] == Array[T] == [T]
Tensor[T, 2] == Matrix[T]
Tensor[T, 3]             // rank three
Tensor[T, 0]             // rank zero, one scalar element
Tensor[T]                // runtime rank (proposed)
[T; 2]                   // optional sugar, not decided
```

Rank denotes the number of axes, not their lengths. Shape remains runtime
metadata. A rank-one tensor of rank-one values is still a nested Array,
which may be ragged; it is not a rectangular rank-two tensor. Preserve the
existing array and semicolon matrix literals, including one-row matrices,
and do not implicitly flatten or rectangularize nested arrays.

| Existing source form | Target meaning |
| --- | --- |
| `[1, 2, 3]` | rank-one Tensor |
| `[1, 2; 3, 4]` | rank-two Tensor |
| `[[1, 2], [3]]` | rank-one Tensor of rank-one values (ragged allowed) |
| `Tensor.zeros[i64]([2,3,4])` | rank-three value, static rank depends on constructor typing |

### Rank and API decisions required before implementation

- Prefer a Tensor-specific fixed-rank descriptor first; do not introduce
  general const generics merely to represent a small nonnegative rank.
  The final fixed/dynamic rank syntax and rank polymorphism are open.
- Fixed-rank to runtime-rank widening can preserve the same value; runtime
  rank to fixed rank must validate the rank. A checked conversion may
  return Result. Preserve static rank information where the operation
  guarantees it. Specify shape-dependent return ranks before implementing
  reshape, reductions and broadcast.
- Preserve rank-one sequence operations (len, push, rest, filter, sort, iter)
  and their element typing. Rank-specific APIs must be guarded by rank, not
  the alias spelling. Numeric operations require their existing supported
  element types; ordinary Array remains usable with nonnumeric elements.
- Resolve existing shape result and transpose signature differences:
  Matrix.shape() returns a pair, Tensor.shape() returns an array;
  Matrix.transpose() takes no arguments, Tensor.transpose(axes) does.
  Prefer a uniform shape array for the family, but record the migration
  before changing existing behavior. A rank-two convenience transpose must
  also work through the equivalent fixed-rank Tensor type.
- Existing toTensor/toMatrix/toArray operations must be classified as
  rank widening/checking, rectangularization, or nested-value conversion.
  Changing only an alias spelling must not require a conversion.
- Keep rank-zero, distinct empty shapes, signed indexing, explicit
  broadcast, shape validation, structural equality and value-independent
  updates. Do not coerce shape, numeric width or rank implicitly.

### Implementation boundaries

The type descriptor, substitution, nominal arguments, unions, aliases,
module export and REPL must preserve rank identity. The runtime may keep
specialized packed, chunked, boxed or dense storage; sharing shape/stride/
offset semantics does not require identical physical layout for every rank.
Do not regress rank-one Array operations or the existing Matrix/Tensor
numerical operations. Preserve currently supported VM/SMT subsets and
diagnose unsupported ranks rather than silently changing semantics. Use
the existing array/storage and dense workloads to measure allocations,
retained memory and runtime before claiming a performance improvement.

This is a migration plan; the current APIs are documented below.

Matrix remains rank two. Tensor[T] has runtime rank and shape.
Both use an immutable buffer with shape, stride and offset metadata.
Matrix transpose shares storage; updates copy logical order. Empty Matrix
dimensions are valid (0,3 and 3,0 are distinct). Nested empty arrays
convert to Matrix with zero columns; an empty outer array is 0x0.

```monkey
let m = [1,2,3;4,5,6]
let t:Tensor[i64] = m.transpose().toTensor()
t.shape() // [3, 2]
t.get([1,-1]) // Some(5)
t.reshape([6]) // Result[Tensor[i64],String]
```

Reshape preserves row-major logical order, sharing contiguous storage
and materializing noncontiguous views. Negative dimensions and overflow
are rejected. Rank zero has one element, accessed with get([]).
Wrong-rank and out-of-range lookups return None; negative coordinates
count from the end. No implicit broadcasting or coercion is introduced.
`Tensor.zeros[T](shape)` constructs a zero-filled Tensor for an explicit
concrete primitive numeric type. Invalid dimensions or size overflow are
diagnostics; this constructor currently limits allocation to 1,048,576
logical elements. Direct coordinate reads return the value or None;
rank mismatch and missing coordinates stop evaluation. Mutable bindings
support indexed updates with snapshot semantics. Rank zero uses get([]).
Tensor literals and Tensor SMT/VM support remain outside this slice. Array still uses its separate optimized storage.

## Axis operations and explicit broadcasting

```monkey
let t = [1, 2, 3; 4, 5, 6].toTensor();
t.rank() // 2
t.transpose([1, 0]).shape() // [3, 2]
t.sliceAxis(1, 1, 3) // Tensor(shape=[2 2], values=[2, 3, 5, 6])
t.map(fn(x) { x * 2 }) // Tensor(shape=[2 3], values=[2, 4, 6, 8, 10, 12])

let row = [1, 2, 3;].toTensor();
row.broadcastTo([2, 3]) // Ok(Tensor(shape=[2 3], values=[1, 2, 3, 1, 2, 3]))
```

Matrix.transpose() retains its no-argument rank-two contract.
Tensor.transpose(axes) requires a complete permutation, including negative
axes counted from the end. A duplicate or out-of-range axis is a diagnostic.
Matrix and Tensor both support sliceAxis(axis,start,stop), a value operation
that preserves rank and clips signed half-open bounds. Invalid axes are
diagnostics. Empty slices retain shape without retaining the backing buffer.
Small slices (fewer than half the base's logical element slots) copy their
selected values. Larger slices and permutations share immutable storage.

Tensor.broadcastTo(shape) is explicit and returns Result[Tensor[T],String].
Align trailing dimensions; new leading axes behave as singleton axes.
Each source dimension must match or be 1. Singleton dimensions may expand
to zero; a zero dimension cannot expand to a positive dimension. Rank zero
can broadcast to any valid shape. Invalid dimension, incompatible shape,
overflow and the 1,048,576 logical-element limit return Err. Broadcasting
uses zero strides and does not duplicate backing slots. Element writes
materialize an independent logical snapshot, so updating one broadcast
coordinate does not change another coordinate or the original value.
Tensor.map evaluates every logical element in row-major order (including
broadcast repetitions) and preserves shape; callbacks are not fused or
silently evaluated once per backing slot.

## Numeric operations

```monkey
let t = [1, 2, 3; 4, 5, 6].toTensor();
t.sum(0) // Tensor(shape=[3], values=[5, 7, 9])
t.min(-1) // Ok(Tensor(shape=[2], values=[1, 4]))
t.max(1) // Ok(Tensor(shape=[2], values=[3, 6]))
[1, 2; 3, 4].matmul([5, 6; 7, 8]) // Ok([19, 22; 43, 50])
t.add([10, 20, 30;].toTensor()) // Ok(Tensor(shape=[2 3], values=[11, 22, 33, 14, 25, 36]))
```

Matrix and Tensor reductions remove one axis and return a Tensor.
Sum uses a zero of the concrete element type, including empty lanes.
Min/max return Result: Err when an empty lane would need an extremum;
if there are no output lanes, the result is an empty Tensor. Invalid
axes or oversized reduction outputs are diagnostics. Accumulate in
increasing logical axis order; no reassociation or implicit widening.

Matrix.matmul(Matrix) and Tensor.matmul(Tensor) require two compatible
rank-two shapes, return Result of the same collection type, and compute
each dot product in increasing inner-axis order. A zero inner dimension
produces typed zero. Batch/vector matmul is not yet supported.

Tensor.add/sub/mul/div explicitly request elementwise arithmetic with
trailing-axis broadcasting. They return Result for incompatible shapes,
size overflow or the existing logical allocation limit. Matrix must be
explicitly converted to Tensor for these methods. No implicit scalar or
collection conversion and no overloaded arithmetic operators are added.
All operations require the same concrete primitive numeric type;
scalar arithmetic failures (including overflow/division by zero) remain
diagnostics rather than Err. Compatibility mode infers numeric type from
the first available element (i64 if all operands are empty). The typed
interpreter carries the checked descriptor for empty numeric inputs.
