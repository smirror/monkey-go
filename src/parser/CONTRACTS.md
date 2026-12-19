# Inline function contracts, design experiment (#561)

**Decision.** Keep the [external CLI](../../docs/reference/verification.md)
for released programs. It supports reusable predicates and existing tooling.
Inline clauses would bring a contract next to its function and eliminate two
name selections. The [test-only parser](contracts_test.go) checks the design.
The production parser rejects the proposed syntax.

| Current selection | Proposed declaration | Meaning |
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
  explicit result type and the body of a named, monomorphic function.
  Treat both words as identifiers elsewhere. For example,
  `fn requires(ensures:i64)->i64 { ensures }` keeps its meaning.
- Each clause holds one pure `Bool` expression. The prototype permits
  parameters, literals and supported scalar prefix/infix operations.
  Reject calls, statement sequences, untyped, mutable or lazy parameters,
  misplaced or repeated clauses and missing or duplicate result binders.
- A precondition sees only arguments. A postcondition also sees the one
  result binder, which cannot shadow an argument. The binder does not
  escape into the body. The prototype lowers predicates to distinct local
  declarations with fresh binders for type checking and [query construction](../verify/query.go).
- A second source for the same clause, including a CLI flag, is an error.
  Preserve selection by name for unannotated code. For `--prove` require
  a true boolean result in addition to the postcondition. Never assume a
  contract at calls or remove overflow checks. Ordinary execution of
  `inc(9223372036854775807)` must still fail.

## What a successful result says

Check safety of the precondition on every input. Where it holds, check
safety of the body and postcondition and truth of the latter. In the seven
cases below the two spellings and a parse/print/parse round trip produce
identical SMT-LIB. The prototype printer covers the single-expression
fixtures without comments.

| Change from the example | Z3 result | Reason |
| --- | --- | --- |
| None | verified | Increment is safe and exact in the domain |
| Omit precondition | failed | Maximum input overflows |
| Use `r == x` | failed | Increment changes the argument |
| Use `1 / x == 1` as precondition | failed | The predicate divides by zero at 0 |
| Use `1 / (r - r) == 1` as postcondition | failed | The postcondition divides by zero |
| Use `false` for both | verified | No input satisfies the precondition |
| Use `true` as postcondition | verified | Only safety is constrained |

Report the checked clauses and distinguish **empty domain**, **witness
found** and **domain unchecked or unknown**. After proving predicate safety,
try `--prove` on a helper returning `!fits(x)`. A counterexample gives a
valid input. A proof means the domain is empty. An inconclusive check
cannot establish either result. Separately flag **unconstrained result**
if a postcondition is safe and true for every argument/result pair, even
when the result is independent of the body. A failed probe alone does
not establish that the specification is useful. These probes work with
the current CLI. The proposed labels are not CLI output today.

## Before adoption

Extend the parser and AST with clause nodes and source spans. Resolve
the result hygienically, type-check the clauses, and point diagnostics at
the original expression or both conflicting declarations. Preserve comments
and layout in `monkey fmt`. Specify how module exports expose contracts and
how CLI predicates in a different module resolve before supporting them.
Update the language reference and add compatibility tests for formatting,
old identifiers, mixed flags, imports, and unchanged Interpreter and VM
behavior without Z3. The prototype accepts only one function per file.
[Translation validation](../verify/README.md) checks all inputs independently
of the contract.
