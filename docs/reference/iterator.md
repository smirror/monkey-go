# Reusable lazy Iterator

```monkey
let it = [1,2,3].iter().map(fn(x){x*2})
it.collect() // [2,4,6]
it.collect() // [2,4,6]
range(1000000).iter().filter(fn(x){x>10}).take(3).collect()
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
Stream, external I/O traversal, additional sources, VM and SMT support
remain separate. No global aliases are introduced.
