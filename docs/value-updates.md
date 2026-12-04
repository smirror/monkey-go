# Non-destructive indexed value updates (#261)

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
Consecutive brackets such as `b[0][0]` are rejected. Nested Arrays and HashMaps retain their existing storage representation.
Rectangular Matrix values are distinct and consume exactly two coordinates
at the end of an update path. Slice selectors remain future work.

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
writes, field updates, and explicit Ref operations are separate features.
The VM is unchanged; the compiler explicitly rejects multidimensional reads until it supports them.
