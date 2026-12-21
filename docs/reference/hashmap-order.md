# HashMap literal evaluation and enumeration

A literal evaluates each key and then its value exactly once, left to right.
Repeated equal keys replace the prior value. This order also applies to
macro-expanded pairs, typed module exports and SMT array stores. A failing
key or value stops evaluation.

keys(), values() and entries() enumerate canonical key order, not insertion
order. `entries()` returns `Array<Tuple<K,V>>`. Kinds sort in the order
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

## Membership, removal and merging

For `table: HashMap<K, V>`, each operation evaluates the receiver then
its argument, once each. The key rules are the same as for `get`.

| Call | Result | Expected cost for n entries |
| --- | --- | --- |
| `table.contains(key: K)` | Bool. A stored `None` counts as present. | One lookup |
| `table.remove(key: K)` | The map without that key. An absent key leaves the value unchanged. | One lookup, plus O(n) time and space if present |
| `table.merge(other: HashMap<K, V>)` | A map containing both sets of entries. The right pair wins for equal keys. | O(n + m) time and space for m entries on the right |

These costs count hashing and comparing a key as a single operation.
String key hashing also reads its bytes. Both map results have type
`HashMap<K, V>` and leave both inputs unchanged. The copy is shallow,
so callbacks stored as values keep their captured cells. Repeatedly
removing individual keys can copy the table many times.

```monkey
let defaults = {"port": 80, "timeout": 30}
let local = defaults.merge({"port": 8080}).remove("timeout");
(defaults.entries(), local.entries()) // ([(port, 80), (timeout, 30)], [(port, 8080)])
```

For a set of keys, use `HashMap<K, Unit>`. The same membership, removal
and merge operations work, with `keys()` for canonical enumeration.

```monkey
let names = {"main": (), "test": ()}
let active = names.merge({"app": ()}).remove("test");
(names.contains("test"), active.keys(), active.contains("test"))
// (true, [app, main], false)
```
