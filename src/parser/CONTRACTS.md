# Inline function contracts

Use `monkey verify --function inc program.mk` to check the example below.
The [CLI predicates](../../docs/reference/verification.md) remain useful
for reusable specifications and expressions that need helper calls.

| CLI selection | Declaration | Meaning |
| --- | --- | --- |
| `--function inc` | `fn inc(x: i64) -> i64` | Select this body for verification |
| `--requires fits` | `requires { x < 9223372036854775807 }` | Restrict inputs after checking the predicate itself |
| `--ensures exact` | `ensures(r) { r - 1 == x }` | Bind the result to `r` and check the relation |

```monkey
fn inc(x: i64) -> i64
    requires { x < 9223372036854775807 }
    ensures(r) { r - 1 == x }
{ x + 1 }
```

## Parsing and scope

- Allow one optional `requires` then one optional `ensures` between an
  explicit result type and the body of a named, top-level, monomorphic function.
  Treat both words as identifiers elsewhere. For example,
  `fn requires(ensures:i64)->i64 { ensures }` keeps its meaning.
- Each clause holds one pure `Bool` expression. Use parameters, boolean
  or numeric literals, and supported prefix/infix operations.
  Allow `isSome()` and `unwrapOr(expr)` only on Option parameters or the
  result, and `len()` only on an Array or Tuple parameter or result.
  Check the fallback recursively. Reject same-named user methods,
  other calls, statement sequences, untyped, mutable or lazy parameters,
  misplaced or repeated clauses and missing or duplicate result binders.
- A precondition sees only arguments. A postcondition also sees the one
  result binder, which cannot shadow an argument. The binder does not
  escape into the body. The [encoder](../verify/contract.go) reuses
  the resolved bindings for each predicate. There is no exported predicate
  or additional parameter at runtime.
- A second source for the same clause, including a CLI flag, is an error.
  Preserve selection by name for unannotated code. For `--prove` require
  a true boolean result in addition to the postcondition. Never assume a
  contract at calls or remove overflow checks. Ordinary execution of
  `inc(9223372036854775807)` must still fail.

## What a successful result says

Check safety of the precondition on every input. Where it holds, check
safety of the body and postcondition and truth of the latter. In the seven
cases below the two spellings and a parse/print/parse round trip produce
identical SMT-LIB in the [end-to-end tests](../verify/contract_test.go).

| Change from the example | Z3 result | Reason |
| --- | --- | --- |
| None | verified | Increment is safe and exact in the domain |
| Omit precondition | failed | Maximum input overflows |
| Use `r == x` | failed | Increment changes the argument |
| Use `1 / x == 1` as precondition | failed | The predicate divides by zero at 0 |
| Use `1 / (r - r) == 1` as postcondition | failed | The postcondition divides by zero |
| Use `false` for both | verified | No input satisfies the precondition |
| Use `true` as postcondition | verified | Only safety is constrained |

After a proof the CLI reports an empty or satisfiable precondition and
flags postconditions that hold safely for every allowed argument and
arbitrary result of the declared types. It reports unknown when those
additional queries are inconclusive. See the [CLI reference](../../docs/reference/verification.md)
for the exact interpretation. [Translation validation](../verify/README.md)
checks all inputs independently of function contracts.
