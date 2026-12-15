# Reusable lazy Iterator

A pipeline describes work without running its callbacks. Each traversal starts
from the beginning and evaluates those callbacks again.

```monkey
let mut calls = 0
let it = [1, 2, 3].iter().map(fn(x) {
    calls += 1
    x * 2
})
calls // 0

let first = it.collect();
(first, calls); // ([2, 4, 6], 3)

let second = it.collect();
(first == second, calls) // (true, 6)
```

A separate example demonstrates short-circuiting: only three matching values
are requested from the lazy range.

```monkey
range(1000000).iter().filter(fn(x) { x > 10 }).take(3).collect()
// [11, 12, 13]
```

Array.map/filter remain eager. Explicit iter() on an Array or Range creates
a reusable Iterator[T] description. map, filter and take create new
descriptions; collect and for-in create a new cursor per traversal and
execute each callback only when demanded. take requires a nonnegative i64
count. A loop break or completed take stops pulling upstream values.
Captures follow existing closure semantics, so repeated traversal may
observe updated captured cells. The source value is an immutable snapshot.
Runtime diagnostics terminate a traversal immediately. Assignment does not
share a cursor. Iterator values have identity equality, like function values.
The interpreter and VM both run these plans. SMT models Iterator identity
only. See [one-shot Stream](../design/stream-boundary.md) for fallible
external input and comparative measurements.

An Iterator yielding tuple or struct elements can use the same irrefutable
binding pattern as an Array, e.g. `for (a, b) in pairs.iter() { ... }`.
The pattern does not change cursor creation or the order of iteration.
