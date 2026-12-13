# Non-destructive indexed value updates

> **Planned changes ([#464](https://github.com/smirror/monkey-go/issues/464),
> [#465](https://github.com/smirror/monkey-go/issues/465)).**
> Public Ref values will be removed; internal capture cells and immutable
> storage sharing will remain. The Tensor-first family will preserve the
> value-update contract for every rank, including rank-one Array and
> rank-two Matrix. The current implementation and examples below are
> unchanged until those migrations are implemented.

```monkey
let a = [[1, 2]];
let mut b = a;
b[0, 0] = 99;
// a is [[1, 2]], b is [[99, 2]]
let mut counts: HashMap[String, i64] = {};
counts["new"] = 1;
counts["new"] += 2;
```

The only multidimensional subscript syntax is a single bracket with
comma-separated coordinates: `array[i]`, `matrix[i, j]`, `tensor[i, j, k]`.
Consecutive brackets such as `b[0][0]` are rejected. Nested Arrays and HashMaps support multiple coordinates in one subscript.
Rectangular Matrix values are distinct and consume exactly two remaining
coordinates within a subscript group. A field step may follow a Matrix cell. Slice selectors are not supported.

An update path must be rooted in a mutable binding. The root cell and
original value are captured first; indices are evaluated once, left to
right, then the RHS is evaluated once. Compound assignment reads the
existing leaf before the RHS. Only on successful evaluation is a new
path built and installed in the original root cell. Unchanged subvalues
may be shared; existing aliases are never mutated. The expression returns
the new leaf value, not the rebuilt container.

Array positions use normal negative-index semantics; out-of-bounds writes
are runtime diagnostics. A HashMap plain assignment may insert a missing
final key. Missing intermediate keys and compound assignment to absent
keys fail before evaluating the RHS. Stored None is an existing value,
not a missing key. Type checking uses the actual stored element type,
not T | None from ordinary index reads. HashMap keys and stored values
must match the existing descriptor; no implicit container widening.

If an index or RHS reassigns the same root, a successful path update
still commits the path reconstructed from the original snapshot. Such
side effects, and effects preceding a failed update, are not rolled back.
No partial update path is installed on failure. String/tuple indexed
writes and implicit Ref dereference remain unsupported. A Ref's explicit
write() operation is separate.


## Named record fields

A mutable root may mix record fields, Array/HashMap indices, and Matrix
subscripts: `items[0].position.x += 1`, `p.values[0] = 42`, or
`m[0, 0].x = 42`. A field access selects existing storage without an
optional lookup. Missing map keys can only be inserted at the final
step of a plain assignment, never when a field or another subscript
follows. The receiver, indices, original field values, and RHS follow
the same single-evaluation/snapshot contract as ordinary indexed updates.
