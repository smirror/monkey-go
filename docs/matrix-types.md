# Rectangular matrix values (#315)

Ordinary arrays and rectangular matrices are separate types.

```monkey
let a = [[1, 2], [3]]; // Array[Array[i64]], ragged rows allowed
let mut b = [1, 2; 3, 4]; // Matrix[i64], shape (2, 2)
b[0, 1] = 99;
b.shape(); // (2, 2)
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
evaluation. Use `m.get(i, j)` for explicit Option[T], including Some(None)
for a present None. Its arguments are eager, as for other builtins.
No implicit unwrapping or row selection via `m[i]`. A Matrix may be the
final two coordinates within a subscript group. For an update, a named
field step can follow a record-valued Matrix cell.

Assignments and compound assignments require a mutable root. They rebuild
the updated Matrix and outer value containers without mutating aliases;
a write outside the shape is a diagnostic. Matrix equality compares shape
and elements structurally. Explicit Ref elements retain their identity.

- `m.shape()`: Tuple[i64,i64] (rows, columns).
- `m.toArray()`: Array[Array[T]], an explicit shape-erasing conversion.
- `a.toMatrix()`: Result[Matrix[T],String]; ragged or empty rows give Err.
  The input must be Array[Array[T]]. No implicit conversion.

Storage is a private, flat row-major slice of ordinary runtime objects.
It is not unboxed numeric storage or a SIMD implementation. Higher-rank
tensors, zero-sized matrices, slicing, broadcasting, matrix arithmetic,
shape-dependent types, and compiler/VM execution are not implemented here.
The existing compiler rejects unsupported Matrix literals and multi-coordinate
access rather than interpreting them as ordinary Arrays.
