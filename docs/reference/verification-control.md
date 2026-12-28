# Verifying nested control and postfix `?`

The [SMT verifier](verification.md) checks only the path that executes each
operation. A `return` inside an operand exits the current function, not just
that operand. `?` unwraps `Some` or `Ok`; `None` or `Err` returns immediately
from the current function, preserving the error payload. A propagated failure
is a value, not a failed safety check.

## Example

Save this as `control.mk`:

```monkey
fn choose(skip: Bool, x: Result<i64, i64>) -> Result<i64, i64> {
    for i in range(2) {
        if skip || x? == 0 { return ok(0) }
    }
    ok(x?)
}
fn exact(skip: Bool, x: Result<i64, i64>, r: Result<i64, i64>) {
    r == (if skip { ok(0) } else { x })
}
fn wrong(skip: Bool, x: Result<i64, i64>, r: Result<i64, i64>) {
    r.isOk()
}
```

```sh
monkey verify --function choose --max-loop-iterations 2 --ensures exact control.mk
monkey verify --function choose --max-loop-iterations 2 --ensures wrong control.mk
```

`exact` verifies. When `skip` is true, `||` skips `x?` and the function
returns `Ok(0)`. Otherwise it returns `x`, including any `Err`. Consequently
`wrong` fails: for example, `choose(false, err(7))` returns `Err(7)`.
A bound of one is insufficient even for `exact`: a nonzero `Ok` needs both
iterations.

## Evaluation order

- Strict operands, constructor fields and eager call arguments run in source
  order. In `1 + (if stop { return 9 } else { 2 })`, `stop` selects a
  function result of `9`, not `10`. An earlier `1 / 0` would still fail
  safety. A later one is skipped after an exit. Each call has its own exits.
- Only the selected `if` branch or `match` arm runs. A pattern miss skips
  its guard. A false guard keeps its writes and tries the next arm; an exit
  or fault does not. `&&` and `||` evaluate their right operand only when needed.
- Initializers, immutable destructuring and return values can contain exits.
  A macro runs its checked expansion in the caller's control context. An
  argument used twice runs twice; an unused argument never runs. Private
  names stay local, while caller-originated declarations use their resolved
  bindings.
- `while` and `while let` retest the condition or subject, including at the
  cutoff. A failure propagated by that last test exits without entering
  another iteration. Range arguments and Array iterables run once. A macro
  can end in a direct `range(...)` call; its preceding statements run first.
  Loop headers run outside their own loop target. `break` and `continue` keep
  earlier local writes and affect only their target, including outer labels.

## Reads and assignments

A direct read checks each coordinate only if the preceding lookup succeeded.
A Tensor also checks rank **before** the first coordinate. For example:

```monkey
fn missing(i: i64, col: Option<i64>) -> Option<Bool> {
    some([[7]][i, col?] == none())
}
fn check() {
    missing(2, none()) == some(true) && missing(0, none()) == none()
}
```

The missing row skips `col?`; an existing row evaluates it and propagates
`None`. By contrast, `.get` evaluates its arguments before lookup, even on
an eventual rank or bounds miss.

An assignment captures the root, each parent and the old value before
running the right side. Coordinates run once. An invalid target (including
an out-of-bounds prefix) fails safety before a later `?` can return. Only a
final plain HashMap assignment can insert a missing key. Exiting a coordinate
or the right side skips the pending store but keeps earlier writes. On normal
completion the assignment expression yields the stored value. For example,
with `let mut n = 3`, `(n += (n = 4))` yields and stores `7`.

## Limits

Loops and mutable locals still require `--max-loop-iterations` (1–32).
A reachable cutoff fails verification; there is no induction or general
termination proof. The usual type, operation and expansion limits apply.
Assignment paths must resolve to mutable local values. Macros do not enable
captured mutation, lazy parameters, external effects or unsupported calls.
The verifier checks unsupported syntax even on skipped paths, except for
coordinates left unannotated after a statically absent Tuple position.
