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
  its guard. A false guard tries the next arm; an exit or fault does not.
  `&&` and `||` evaluate their right operand only when needed.
- Supported initializers, immutable destructuring, assignment right sides
  and return values may contain transfers. A failing assignment target is
  checked before the right side. Exiting the right side skips the store.
- `while` and `while let` retest the condition or subject, including at the
  cutoff. A failure propagated by that last test exits without entering
  another iteration. Range arguments and Array iterables run once. Loop
  headers run outside their own loop target. `break` and `continue` keep
  earlier local writes and affect only their target, including outer labels.

## Limits

Loops and mutable locals still require `--max-loop-iterations` (1–32).
A reachable cutoff fails verification; there is no induction or general
termination proof. The usual type, operation and expansion limits apply.

Control transfers in macro expansions, assignment targets, multi-coordinate
subscripts and direct Tensor subscripts are rejected, even on a skipped
path. Some coordinates are conditional on earlier lookups or runtime rank;
treating them as eager would be incorrect. The verifier accepts assignments as statements, not
as arbitrary operands. Statement-level `if` and branches containing control
flow can merge local writes; this does not enable general mutation in pure
nested expressions, captured state, lazy parameters or external effects.
