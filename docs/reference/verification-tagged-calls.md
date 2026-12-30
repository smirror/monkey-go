# Verifying Option and Result callbacks

The [SMT verifier](verification.md) checks the receiver once. Its safety is
required even when the callback is skipped. For a symbolic receiver, the
same tag test selects both the returned value and the safety obligations
of the [member call](member-access.md#option-result-and-iterator-methods).

For an Option `a` or a Result `r`:

| Call | Callback runs on | Returns when active | Otherwise |
| --- | --- | --- | --- |
| `a.map(f)` | `Some(x)` | `Some(f(x))` | `None` |
| `a.andThen(f)` | `Some(x)` | `f(x)` | `None` |
| `a.orElse(f)` | `None` | `f()` | `Some(x)` |
| `r.map(f)` | `Ok(x)` | `Ok(f(x))` | `Err(e)` |
| `r.mapErr(f)` | `Err(e)` | `Err(f(e))` | `Ok(x)` |
| `r.andThen(f)` | `Ok(x)` | `f(x)` | `Err(e)` |
| `r.orElse(f)` | `Err(e)` | `f(e)` | `Ok(x)` |

`map` and `mapErr` wrap the callback result even when it is itself tagged.
`andThen` and `orElse` take a callback returning an Option or Result of the
corresponding kind. The inactive payload is preserved even if the checked
output type widens to accommodate another alternative.

## Examples

Save these functions as `tagged.mk`:

```monkey
fn double(x: i64) { x * 2 }

fn option() {
    some(21).map(double).orElse(fn() { some(1 / 0) }) == some(42)
}

fn recover() {
    let r: Result<i64, i64> = err(7)
    let skipped = r.map(fn(x) { x / 0 }).andThen(fn(x) { ok(x / 0) })
    skipped.mapErr(fn(e) { e - 1 }).orElse(fn(e) { ok(e) }) == ok(6)
}

fn unsafe(a: Option<i64>) {
    a.map(fn(x) { 42 / x }).isSome() == a.isSome()
}
```

```sh
./monkey verify --function option --prove tagged.mk
./monkey verify --function recover --prove tagged.mk
./monkey verify --function unsafe --prove tagged.mk
```

The first two verify. `Some(42)` skips the fallback, and `Err(7)` skips
both success callbacks. The last fails: `Some(0)` executes a division
by zero before the tag can be observed. In contrast to `orElse`,
`unwrapOr(1 / 0)` evaluates its argument regardless of the tag.

## Limits

Use a direct function literal or the name of a checked immutable top-level
function in the same source unit. An inferred generic instance must have a
concrete signature. The verifier expands the body, not the callback's
contract. Normal call limits apply, including immutable eager parameters,
no captured local values, and no I/O. A callback expression
such as `makeCallback()` is itself eager, so it is rejected even on a
bare `none()`; an unknown function parameter is not a checked body either.

The verifier builds both possible branches for a symbolic tag. Unsupported
code in either branch can prevent verification even if a precondition
rules it out. A bare `None` has no `Some` branch, and variants with a
`Never` payload cannot occur. These do not require a callback invocation.
