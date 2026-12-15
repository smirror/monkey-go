# HashMap literal evaluation and enumeration

A literal evaluates each key and then its value exactly once, left to right.
Repeated equal keys replace the prior value. This order also applies to
macro-expanded pairs, typed module exports and SMT array stores. A failing
key or value stops evaluation.

keys(), values() and entries() enumerate canonical key order, not insertion
order. `entries()` returns `Array[Tuple[K,V]]`. Kinds sort in the order
Bool (false first), Integer, then String (byte order). Integers compare
by exact mathematical value across primitive widths. Defined keys retain
their nominal identity. String hash keys retain their full text in addition to the digest,
so distinct strings cannot be collapsed by a digest collision.

```monkey
let mut order = 0
fn mark(x: i64) { order = order * 10 + x; x }
let table = {mark(2): mark(3), mark(1): mark(4), mark(2): mark(5)};
(order, table.entries()) // (231425, [(1, 4), (2, 5)])
```

Defined scalar keys based on integers, Bool or String are grouped by primitive kind and then by outer nominal identity (primitive first, then declaration identity), before comparing their underlying value. A chain retains its outer identity; no implicit unwrapping is used for lookup.
