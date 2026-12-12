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
Tensor literals, arithmetic, axis reductions, matrix multiplication and Tensor
SMT/VM support remain outside this slice. Array still uses its separate optimized storage.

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
