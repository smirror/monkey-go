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
Tensor literals, zeros, direct multidimensional subscript/write syntax,
axis slicing, arithmetic, broadcasting, and Tensor SMT/VM support are
outside this first slice. Array still uses its separate optimized storage.
