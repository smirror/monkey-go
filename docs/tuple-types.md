# Tuples (#264, fixed-length values)

A tuple is a positional, fixed-length value, with one static type per
position. Use a comma inside parentheses to construct a tuple, and the
existing square-bracket type constructor notation for annotations.

```monkey
let entry: Tuple[i64, String] = (42, "text");
let singleton = (42,);
let unit = ();
let grouped = (42);
let pair = fn[T](x: T) -> Tuple[T, Bool] { (x, true) };
pair("text")[0];
```

The empty expression () is Unit, not a zero-length tuple; (x) is grouping,
and (x,) has one element. Tuple[T] denotes that one-element type.
Tuple type annotations require one or more arguments. Tuple elements
evaluate once in source order; errors and control exits propagate.

A direct literal index into a statically known tuple has that position's
type, or None if out of range. Negative indices count from the end.
Other integer indices return the union of possible element types and None.
get returns an explicit Option with the corresponding payload, including
Option[Never] for a known missing position. len returns the fixed length.
There is no implicit extraction of a stored Option. Arrays retain their
existing index rules.

Tuples and Arrays are distinct runtime values. type reports TUPLE;
equality compares corresponding elements structurally with the shared
numeric equality rules. Tuples are not hash keys. Assignment of existing
tuple values is invariant in this initial slice, while contextual tuple
literals may adopt the expected positional types. No new implicit
conversion of variables is introduced.

This slice supports construction, returning and passing tuples, length,
lookup and equality in the interpreter and checked mode. Destructuring
binders and tuple match patterns are supported; see
[pattern matching](pattern-matching.md). The compiler/VM is
not modified by this work; unsupported tuples are diagnosed in that backend.

## Destructuring declarations

```monkey
let pair = fn() -> Tuple[i64, String] { (42, "text") };
let (number, label) = pair();
let mut ((a, _), b) = ((1, true), 2);
a += b;
let (x, y): Tuple[f64, Array[i64]] = (1, []);
```

The initializer evaluates once, before any of the names become visible.
A destructuring declaration yields its initializer value, like an ordinary
let. Names are immutable unless the declaration uses let mut, which makes
all its binders mutable. Wildcards do not bind, a nested () requires Unit,
and every tuple shape and arity must be statically guaranteed in typed mode.
An annotation on the whole pattern supplies positional expected types.
No refutable tags or scalar literal tests are allowed in let; use match.
All leaf declarations are installed only after the complete pattern
matches. In unchecked mode a shape mismatch is a runtime diagnostic;
initializer effects are retained, but none of the pattern's names are
installed on mismatch. Existing closure captures are unaffected by shadowing.
Inferred mutable callable leaves do not implicitly generalize. Explicit
callable annotations or direct tuple literal functions retain known modes
as applicable; unknown callable shapes remain conservative.
