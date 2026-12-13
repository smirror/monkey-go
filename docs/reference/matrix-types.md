# Rectangular matrix values

Ordinary arrays and rectangular matrices are separate types.

```monkey
let a = [[1, 2], [3]]; // Array[Array[i64]], ragged rows allowed
let mut b: Matrix[i64] = [[1, 2], [3, 4]]; // shape (2, 2)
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
- `m.map(fn)`: Matrix[U], using a callback from T to U. Preserves shape,
  runs the callback exactly once per element in row-major order, and
  returns a new matrix without converting to nested arrays. Callback
  errors stop immediately; completed effects and Ref identities remain.
  Option/Result/Unit are ordinary mapped payloads, not implicit failure.
- `m.toArray()`: Array[Array[T]], an explicit shape-erasing conversion.
- `a.toMatrix()`: Result[Matrix[T],String]; ragged rows give Err. Empty rectangular rows give a zero-width Matrix;
  an empty outer array gives shape (0, 0). The input must be Array[Array[T]]. No implicit conversion.

Zero-sized shapes, axis slicing, transpose, Tensor conversion, reductions
and matmul are described in [Dense Matrix and Tensor](dense-tensor.md).
Matrix literals remain nonempty; dimensions are runtime metadata.

```monkey
let m = [1, 2; 3, 4];
m.map(fn(x) { x * 2 }); // [2, 4; 6, 8]
m.map(fn(x) { string(x) }); // Matrix[String]
m.shape(); // (2, 2)
```

Matrix.filter() is intentionally not supported because element removal
does not preserve rectangularity. Use Tensor for arbitrary rank and explicit broadcasting.

## Contextual literal syntax

Prefer ordinary nested array literal syntax with an expected `Matrix[T]`
type, such as `let m: Matrix[i64] = [[1, 2], [3, 4]]`. The expected type
may also come from a parameter, return annotation, field or assignment.
The checker requires nonempty equally sized literal rows, fits each cell
using T and lowers to the existing rectangular Matrix representation.
Unannotated nested arrays still infer Array[Array[T]], including ragged
rows. Nonliteral rows and previously constructed arrays are not implicitly
converted; use `toMatrix()` for runtime shape checking. Existing nonempty
literal restrictions apply (use the existing APIs for empty shapes).
The old semicolon spelling remains temporarily accepted for migration of
fixtures and pending backend changes. Runtime inspection is unchanged.
