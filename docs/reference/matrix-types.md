# Rectangular matrix values

> **Planned migration ([#465](https://github.com/smirror/monkey-go/issues/465)).**
> Matrix remains a distinct rank-two type in the current implementation.
> The target is a rank-two specialization of Tensor, with Array as rank one.
> Preserve the semicolon-delimited matrix literal and the distinction from
> ragged nested arrays. See [Tensor-first type family](dense-tensor.md#tensor-first-type-family-design-target).
> The annotation is `[T;]`, `Matrix[T]` or `Tensor[T, 2]` (equivalent spellings).
> `shape()` now returns `Array[i64]` for all three sequence types;
> `transpose()` remains available for rank two.

Ordinary arrays and rectangular matrices are separate types. The type
annotation `[T;]` is shorthand for `Matrix[T]`; `[[T]]` is still a nested
Array. The semicolon marks rank two, not a fixed axis length. `[T; N]` is
not supported.

```monkey
let a = [[1, 2], [3]]; // Array[Array[i64]], ragged rows allowed
let mut b = [1, 2; 3, 4]; // Matrix[i64], shape (2, 2)
b[0, 1] = 99;
b.shape(); // [2, 2]
```

Commas separate elements; semicolons separate rows. A trailing semicolon
is allowed, and distinguishes a single-row Matrix from a one-dimensional
Array: `[1, 2;]` has shape (1, 2); `[1; 2]` has shape (2, 1).
Each row must have the same positive width. Empty matrix literals and
consecutive semicolons are not supported. `[]` remains an empty Array.
A malformed literal is diagnosed during parsing before any element runs.

Matrix[T] carries the invariant element type T, not type-level dimensions.
Rows and columns are immutable runtime metadata. Elements evaluate once
in row-major source order. As with Array, heterogeneous values infer a
Union, and an explicit Matrix[T] annotation checks each element (including
contextual exact numeric literal fitting). Nested arrays remain available;
a Matrix can itself be stored in an Array, HashMap, tuple, record or Ref.

A Matrix requires two integer coordinates. Negative indices count from
the end of their axis. A read returns T | None; a missing row skips column
evaluation. Use `m.get(i, j)` or `m.get([i, j])` for explicit Option[T], including Some(None)
for a present None. Its arguments are eager, as for other builtins.
No implicit unwrapping or row selection via `m[i]`. A Matrix may be the
final two coordinates within a subscript group. For an update, a named
field step can follow a record-valued Matrix cell.

Assignments and compound assignments require a mutable root. They rebuild
the updated Matrix and outer value containers without mutating aliases;
a write outside the shape is a diagnostic. Matrix equality compares shape
and elements structurally. Explicit Ref elements retain their identity.

- `m.shape()`: Array[i64] containing `[rows, columns]`. This replaces the former tuple result; use `get(0)` and `get(1)` for optional axis lookup.
- `m.map(fn)`: Matrix[U], using a callback from T to U. Preserves shape,
  runs the callback exactly once per element in row-major order, and
  returns a new matrix without converting to nested arrays. Callback
  errors stop immediately; completed effects and Ref identities remain.
  Option/Result/Unit are ordinary mapped payloads, not implicit failure.
- `m.toNestedArray()`: Array[Array[T]], an explicit shape-erasing conversion.
  `m.toArray()` remains its compatibility spelling.
- `m.flatten()`: Array[T] in logical row-major order; transpose changes that order.
- `a.toMatrix()`: Result[Matrix[T],String]; ragged rows give Err. Empty rectangular rows give a zero-width Matrix;
  an empty outer array gives shape (0, 0). The input must be Array[Array[T]]. No implicit conversion.

Zero-sized shapes, axis slicing, transpose, Tensor conversion, reductions
and matmul are described in [Dense Matrix and Tensor](dense-tensor.md).
Matrix literals remain nonempty; dimensions are runtime metadata.

```monkey
let m = [1, 2; 3, 4];
m.map(fn(x) { x * 2 }); // [2, 4; 6, 8]
m.map(fn(x) { string(x) }); // Matrix[String]
m.shape(); // [2, 2]
```

Matrix.filter() is intentionally not supported because element removal
does not preserve rectangularity. Use Tensor for arbitrary rank and explicit broadcasting.
