# Intrinsic receiver methods

Data operations have one public spelling. Old free-function names are not
builtins, even as first-class values; an ordinary user function may still
use such a name. A free function with the same name does not intercept a method call.

| Receiver | Methods |
| --- | --- |
| Array | len(), iter(), first(), last(), rest(), push(value), reverse(), filter(fn), sort([less]) |
| Array of Arrays | toMatrix() |
| [Primitive integers, floats, Bool, String](standard-library.md#scalar-formatting) | format(spec) |
| String | get(i), len(), iter(), contains(text), startsWith(prefix), endsWith(suffix), split(sep), replace(old, new), trim(), upper(), lower() |
| Tuple | get(i), len() |
| [HashMap](hashmap-order.md) | get(key), contains(key), remove(key), merge(other), len(), keys(), values(), entries() |
| Range | iter() |
| [Iterator](iterator.md) | map(fn), filter(fn), take(n), enumerate(), zip(other), flatMap(fn), collect() |
| [Stream](../design/stream-boundary.md) | map(fn), filter(fn), take(n), next(), collect(), use(fn), close() |
| Array, Matrix, Tensor | get(coordinates), shape(), rank(), size(), map(fn), flatten(), reshape(shape), transpose(axes), sliceAxis(axis, start, stop), broadcastTo(shape) |
| Matrix | transpose(), toArray() |
| Numeric Array, Matrix, Tensor | add(other), sub(other), mul(other), div(other) |
| Numeric Array, Matrix, Tensor with an axis | sum(axis), min(axis), max(axis) |
| Numeric Array, Matrix, Tensor (nonzero rank) | matmul(other) |
| Option / None | isSome(), unwrapOr(fallback) |
| Result | isOk(), errorValue(), unwrapOr(fallback), andThen(fn), orElse(fn) |

```monkey
let pairs = {"b": 2, "a": 1}.entries();
let first = range(10).iter().filter(fn(x) { x > 2 }).take(2).collect();
let m = [1, 2; 3, 4].map(fn(x) { x * 2 });
(pairs, first, m.get(1, 0))
```

Pass coordinates separately or as one integer array, e.g. `m.get(1, 0)`
or `m.get([1, 0])`. See [dense tensors](dense-tensor.md) for rank and
shape requirements and [iterators](iterator.md) for lazy evaluation.

A call evaluates the receiver once before its eager arguments. Intrinsic
typing uses the existing operation rules, including contextual callbacks,
Option/Result narrowing and Matrix shape checks.
`shape()` returns `Array<i64>` for Array, Matrix and Tensor. Array shape contains
one length, including `[0]` for an empty array; nested arrays are not flattened.
`flatten()` produces rank one without recursively flattening nested elements.
Value-returning operations do not mutate the receiver (e.g. push returns a
new Array).

Direct intrinsic operations do not create bound method values. To pass an
operation as a callback, use an explicit function, e.g. `fn(x) { x.len() }`.
A method selected through an explicit interface contract can be bound.
A callable field on a record follows its own signature, including lazy
parameters, even when its name matches an intrinsic.
User-defined methods on nominal types are described in [user-defined methods](user-methods.md).

The same dot syntax qualifies type members, including Enum variants and numeric conversions;
see [member access](member-access.md). Intrinsic methods remain operations
on values, and type qualification does not evaluate a runtime receiver.
