# Intrinsic receiver methods

Data operations have one public spelling. Old free-function names are not
builtins, even as first-class values; an ordinary user function may still
use such a name. No macro expansion, lexical free-function lookup or implicit
receiver injection into user functions occurs.

| Receiver | Methods |
| --- | --- |
| Array | get(i), len(), first(), last(), rest(), push(value), reverse(), map(fn), filter(fn), sort([less]), toMatrix() |
| String | get(i), len(), split(sep), replace(old, new), trim(), upper(), lower() |
| Tuple | get(i), len() |
| HashMap | get(key), keys(), values() |
| Matrix | get(row, column), shape(), toArray() |
| Option / None | isSome(), unwrapOr(fallback) |
| Result | isOk(), errorValue(), unwrapOr(fallback), andThen(fn), orElse(fn) |
| Ref | read(), write(value) |

```monkey
let xs = [3, 1, 2];
let result = xs.map(fn(x) { x * 2 }).filter(fn(x) { x > 2 }).sort();
let m = [1, 2; 3, 4];
m.get(0, 1).unwrapOr(0);
let a = m.toArray();
let cell = ref(1);
cell.write(42);
cell.read();
```

Factories and cross-type/global operations remain functions: ref, some,
none, ok, err, range, int, float, string, type, print, args, input,
read_file, write_file and import. User functions and macros are unchanged.

A call evaluates the receiver once before its eager arguments. Intrinsic
typing uses the existing operation rules, including contextual callbacks,
Option/Result narrowing, invariant Ref payloads, and Matrix shape checks.
Value-returning operations do not mutate the receiver (e.g. push returns a
new Array). Ref.write is the explicit shared-mutation boundary.

Methods are not first-class bound values in this slice. To pass an operation
as a callback, use an explicit function, e.g. fn(x) { x.len() }.
Record callable fields retain their field values; where a field shares an
intrinsic name and takes by-name arguments, read it into a binding first.
User-defined methods on nominal types are described in [user-defined methods](user-methods.md). No classes, traits or VM support are added.

The same dot syntax qualifies type members (currently Enum variants);
see [member access](member-access.md). Intrinsic methods remain operations
on values, and type qualification does not evaluate a runtime receiver.
