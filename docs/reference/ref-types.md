# Shared state and value semantics

Public `Ref<T>`, `ref(value)`, and the intrinsic `read()` and `write(value)`
operations have been removed ([#464](https://github.com/smirror/monkey-go/issues/464)).
Ordinary values remain independent after assignment and path updates. Functions
can capture mutable lexical bindings. Aliases of a function share its captured
environment; independent calls to the enclosing function create separate cells.

```monkey
fn counter() {
    let mut n = 0
    fn() {
        n += 1
        n
    }
}
let next = counter()
let shared = next
let other = counter();
(next(), shared(), other()) // (1, 2, 1)
```

The cells are internal implementation details, not ordinary language values.
There is no public replacement Cell type, implicit dereference, borrowing, or
lifetime syntax. [Checked ownership](./ownership.md) restricts moves of
opt-in structs; it does not expose the internal cells. Graphs may use explicit IDs and ordinary collections.
User-defined types and functions named Ref or ref, and user-defined read/write
methods, are not reserved by the removed feature.

See [value updates](value-updates.md).
