# Dense Matrix and Tensor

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
