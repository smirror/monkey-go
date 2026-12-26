# Pattern matching

```monkey
let item: Option<i64> = [1, 2].get(0);
match item {
    Option.Some(value) => value + 1,
    Option.None => 0,
};

let result: Result<i64, String> = Result.Err("not found");
match result {
    Result.Ok(value) => value,
    Result.Err(message) => { print(message); 0 },
};
```

The subject is evaluated once; arms are tried in source order. Each arm has
a fresh lexical scope and immutable binders. A body may be an expression or
block; its value is the match result. Return, break, continue and runtime
diagnostics propagate. Supported patterns are Option.Some(p), Option.None, Result.Ok(p), Result.Err(p),
_, a bare binding identifier, scalar literals, and fixed-length tuple
patterns. Nested tags and tuples are supported.

## Constructing and matching tags

Use the qualified spelling when you want the same tag name in expressions
and patterns. The argument in an expression supplies a value; the argument
in a pattern tests or binds the payload.

| Qualified expression | Qualified pattern | Short expression | Short pattern |
|---|---|---|---|
| `Option.Some(42)` | `Option.Some(x)` | `some(42)` | `Some(x)` |
| `Option.None` | `Option.None` | `none()` | `None` |
| `Result.Ok(42)` | `Result.Ok(x)` | `ok(42)` | `Ok(x)` |
| `Result.Err("bad")` | `Result.Err(e)` | `err("bad")` | `Err(e)` |

Short expressions are ordinary prelude calls. If a local function named
`some` shadows the prelude function, use `Option.Some(42)` to construct a
value. In expressions `Some`, `None`, `Ok` and `Err` are ordinary names,
not additional constructors. For example, `fn Some(x) { x + 1 }` makes
`Some(41)` return the integer 42, not an Option.

In checked code, `Option<i64>.Some(42)` can specify the type at construction.
Match it with `Option.Some(x)`, not `Option<i64>.Some(x)`: the subject
already supplies the type. This rule is specific to Option and Result;
a user-defined enum pattern can include type arguments.

Prefer `Option.None` without parentheses. `Option.None()` is accepted in
both positions for compatibility, but the short pattern is `None`, never
`None()`. Lowercase constructor calls in a pattern are syntax errors,
including in `if let` and `while let`. A bare lowercase name is a binding:
in `match some(1) { none => 0 }` it binds the entire subject, so the arm
matches and returns 0.

`check --types` and the language server warn about an unused `none`
binding at the top of a match arm when `None` can still reach that arm.
Use `None` to match absence and `_` to match any remaining value.
A reference to the binding in a guard, body or closure makes its use
explicit. This warning leaves the exit status and runtime behavior unchanged.

## Coverage

Static coverage partitions Option and Result tags and unions recursively,
rejecting missing cases and unreachable/incompatible arms. A Result arm
with Never payload is impossible. For direct indexing, match the raw
T | None value with Option.None and a binding/wildcard. No implicit unwrapping.
Unchecked execution reports an unmatched subject as a runtime diagnostic.

## Scalar literals

```monkey
match Option.Some(true) {
    Option.Some(true) => "yes",
    Option.Some(false) => "no",
    Option.None => "missing",
};
match 42 {
    0 => "zero",
    42 => "answer",
    _ => "other",
};
```

Bool, Unit, String, integer and float literals (including negative numeric
literals) are patterns. Comparison follows existing exact value equality;
1 and 1.0 cover the same numeric value. Bool and Unit can be exhausted
by literals alone; open numeric/string domains require a remaining binder
or wildcard. Duplicate or impossible literal arms are diagnosed. Arbitrary
expressions in patterns are not allowed.

The keyword match is reserved. Guards and [named Struct patterns](struct-patterns.md)
are supported.

## Conditional binding

Use `if let` for a single pattern and `while let` to repeat on success.

```monkey
let xs = [20, 22];
if let Some(first) = xs.get(0) { print(first) }
let mut i = 0;
let mut sum = 0;
while let Some(x) = xs.get(i) {
    sum += x;
    i += 1;
}
(sum, i)
```

```monkey
fn valueOrZero(item: Option<i64>) -> i64 {
    if let Some(x) = item { x } else { 0 }
}
(valueOrZero(some(42)), valueOrZero(none()))
```

`if let P = e { yes } else { no }` is a two-arm match on `e` with a
wildcard fallback. An `else if` or `else if let` places the
next conditional inside that fallback. Both blocks have their own scope. Without `else`,
the expression returns Unit on either normal path. A failed match skips
the success block. A plain `if` keeps its existing surrounding scope.

`while let P = e { body }` evaluates `e` once per test, including the
final failed test, in the surrounding scope. Only the body sees the new
immutable bindings. Each iteration gives closures fresh bindings. A failed
test or `break` finishes with Unit. A `continue` starts the next test.
Labels on the loop apply to the body. Exits from the subject still target
the enclosing context. Neither form rolls back effects. Errors, `return`,
`?` and transfers to outer loops propagate as usual.

Use existing match patterns, including nested products and tags. A bare
binder or wildcard always succeeds and is rejected. Typed execution also
rejects patterns that cannot match or that cover every possible value of
the subject. Use an ordinary binding for unconditional decomposition.
For additional tests after binding, use a [match guard](#match-guards).

Both engines support these forms. Bounded verification uses the existing
pure match subset for `if let` and the [loop bound](verification.md#bounded-loops-and-local-state)
for `while let`.

## Tuple patterns

```monkey
match (true, Option.Some(42)) {
    (true, Option.Some(v)) => v,
    (true, Option.None) => 0,
    (false, _) => -1,
};
```

A tuple pattern must have the same arity as its subject. A singleton
pattern requires a comma, e.g. (x,); () remains the Unit pattern. Tuples
can contain nested tagged, tuple, literal, wildcard or binding patterns.
A binder name may occur only once in an arm. Each binder has its own
positional type and immutable arm-local scope. Coverage checks combinations of positional patterns.
A missing combination is non-exhaustive; an already covered combination
is unreachable.

## Enum patterns

```monkey
enum Event { Idle, Move(i64, i64) }
match Event.Move(20, 22) {
    Event.Idle => 0,
    Event.Move(x, y) => x + y,
};
```

Qualified enum patterns resolve the nominal declaration and exact tag.
Payload positions can contain nested tagged, literal, tuple, enum or
binding patterns. Coverage checks all inhabited variants and combinations of payload patterns. See
[enum types](enum-types.md).

Unlike a nominal enum, [Option and Result](#constructing-and-matching-tags)
use a tag qualifier without type arguments in patterns.

## Match guards

```monkey
let v: Option<i64> = some(42)
match v { Option.Some(n) if n > 0 => n, Option.Some(_) => 0, Option.None => -1 }
```

Evaluate the optional Bool guard exactly once, only after the pattern has matched and bound its names. False continues to the following arm without rolling back effects. Guarded arms do not contribute to exhaustive coverage. Return, propagation and loop control keep their enclosing execution boundary. SMT supports guards in its pure expression subset, preserving conditional safety and fallthrough. Shared-state effects and unsupported control transfers in guards remain explicit verification boundaries.
