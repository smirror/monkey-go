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

Terminal methods `fold`, `find`, `any` and `all` traverse the pipeline;
`any` and `all` stop as soon as their answer is known. Equivalent functions
remain in `std:seq` and [`std:search`](standard-library.md#searching-iterators)
for compatibility. To request the first three matching values, combine
`filter` and `take`.

```monkey
range(1000000).iter().filter(fn(x) { x > 10 }).take(3).collect()
// [11, 12, 13]
```

Array.map/filter remain eager. Explicit iter() on an Array, Range or String creates
a reusable Iterator&lt;T> description. map, filter and take create new
descriptions; collect and for-in create a new cursor per traversal and
execute each callback only when demanded. take requires a nonnegative i64
count. A loop break or completed take stops pulling upstream values.
Captures follow existing closure semantics, so repeated traversal may
observe updated captured cells. The source value is an immutable snapshot.
Runtime diagnostics terminate a traversal immediately. Assignment does not
share a cursor. Iterator values have identity equality, like function values.
The interpreter and VM both run these plans. SMT supports
[bounded, pure Iterator pipelines](verification-iterator.md).
See [one-shot Stream](../design/stream-boundary.md) for fallible
external input and comparative measurements.

An Iterator yielding tuple or struct elements can use the same irrefutable
binding pattern as an Array, e.g. `for (a, b) in pairs.iter() { ... }`.
The pattern does not change cursor creation or the order of iteration.

## Combining iterators

Use `flatMap` to turn each input into an Iterator and read its elements
before moving to the next input. Empty iterators contribute no elements.
The following example numbers Unicode scalars across word boundaries.

```monkey
let letters = ["a", "", "日本"].iter().flatMap(fn(word) { word.iter() })
let numbered = letters.enumerate()
let tags = ["first", "second"].iter()
numbered.zip(tags).collect() // [((0, a), first), ((1, 日), second)]
numbered.collect() // [(0, a), (1, 日), (2, 本)]
```

For a receiver of type `Iterator<T>`, these methods return reusable plans.

| Method | Result | Per-traversal state |
| --- | --- | --- |
| `enumerate()` | `Iterator<Tuple<i64, T>>` | One counter starting at zero. Requesting a value beyond the largest i64 index fails. |
| `zip(other: Iterator<U>)` | `Iterator<Tuple<T, U>>` | One cursor per input, even when both inputs are the same plan. |
| `flatMap(f: fn(T) -> Iterator<U>)` | `Iterator<U>` | The outer cursor and at most one active inner cursor at a time. |

The receiver and argument expressions run once, left to right, when the
plan is built. No elements are pulled until traversal. For each requested
pair, `zip` pulls the left side first. If that side ends, the right side
is untouched. If the right side ends first, one extra left value has
already been read and its side effects are visible. A completed `take`
does not request another pair.

Each step of `enumerate` or `zip` adds constant work to the input pulls.
`flatMap` invokes the function once per outer element reached. One output
can require skipping many empty iterators. An infinite inner iterator
prevents subsequent outer calls. To bound work on empty inputs, apply
`take` to the outer iterator before `flatMap`. A callback can recursively
return its own plan, so nesting more than 256 active expansions through
returned iterators raises a runtime diagnostic. This limit does not count
successive inner iterators. All three methods propagate the first error
and stop the traversal.

Use `.iter()` to supply an Array, Range or String. For two arrays,
[`std:seq.zip`](standard-library.md) does that for you. A one-shot
`Stream` cannot be used as a replayable input or as a callback result.

## Choosing the source

`for` accepts an Array, a Range or an Iterator. For other sources, call
an explicit method that returns `Iterator<T>`. The loop never invokes a method
by name. A user method named `iter` has the same rules as any other method.

| Source | Expression | Element |
| --- | --- | --- |
| Array of T | `xs.iter()` | T |
| Range | `range(n).iter()` | i64 |
| String | `s.iter()` | String, one UTF-8 decoding unit |
| HashMap | `table.entries().iter()` | (K, V), in canonical key order |

String iteration matches indexing, including one unit per invalid byte.
Combining marks occupy separate units. HashMap projections materialize an
Array before iteration. A heterogeneous tuple uses destructuring. A Stream
requires explicit consumption with `next()` or `collect()`.

```monkey
let units = "a雪🌱".iter().take(2).collect()
let pairs = {3: 30, 1: 10}.entries().iter().collect();
(units, pairs) // ([a, 雪], [(1, 10), (3, 30)])
```

## Building a traversal

`Iterator.unfold(seed, step)` evaluates the seed and the function expression
once, left to right. If the seed has type `S`, the step has type
`fn(S) -> Option<(T, S)>`. Each pull returns one element and the next state
in `Some((item, next))`, or ends the traversal with `None`. Supply the element
type as `Iterator<T>.unfold(...)` or in a binding annotation when inference
needs it. The factory is called directly.

For example, a tree can expose its values in depth-first order. Each cursor
starts with its own stack containing the root. Pushing children in reverse
order visits the leftmost child first.

```monkey
struct Node<T> { value: T, children: Array<Node<T>> }
method<T> Node<T>.iter(self) -> Iterator<T> {
    Iterator.unfold([self], fn(stack) {
        let node = stack.last()?
        let mut rest = stack[:-1]
        for child in node.children.reverse() { rest = rest.push(child) }
        some((node.value, rest))
    })
}
let left = Node<i64> { value: 2, children: [] }
let right = Node<i64> { value: 3, children: [] }
let tree = Node { value: 1, children: [left, right] }
let walk = tree.iter();
(walk.take(2).collect(), walk.collect()) // ([1, 2], [1, 2, 3])
```

A step that always returns `Some` describes an infinite sequence. Limit it
with `take` or break out of the loop. `take(0)` never calls the step.
A step can capture mutable cells. Replaying a plan resets the cursor state
and preserves changes to those cells. A callback error stops that traversal.
