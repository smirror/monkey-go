# Exhaustive cross-check of a verification query

Use this opt-in command to check both the generated **counterexample
predicate** and Z3's answer for one small, finite input domain. It leaves
[ordinary verification](verification.md) unchanged. With Z3 on `PATH`, save
this as `bounded.mk`:

```monkey
fn withdraw(balance: u8, amount: u8) -> u8
    requires { amount <= balance }
    ensures(r) { r + amount == balance }
{ balance - amount }

fn negate(x: i8, enabled: Bool) {
    if (enabled) { -x } else { x }
}
```

From the repository root:

```sh
go run ./cmd/monkey-crosscheck --function withdraw bounded.mk
go run ./cmd/monkey-crosscheck --function negate bounded.mk
```

`withdraw` verifies after all 65,536 assignments. `negate` fails after 512:
`x = -128`, `enabled = true` overflows. Only cross-checked UNSAT exits
successfully. `--prove` additionally requires a true Bool result. `--timeout`
(default `10s`) covers solving, model retrieval and cross-checking together.
Missing Z3, cancellation, unknown, unsupported input, incomplete evidence
and disagreements all fail; there is no fallback to sampling or ordinary
verification.

## What is compared

1. Read the parameter domains from successful static analysis. Check the
   actual query's symbol mapping, sorts, exact integer range guards and
   command structure. A missing upper bound could admit extra models that
   testing only legal input values would never detect.
2. Enumerate the full Cartesian product, including inputs excluded by
   `requires`. Run the allowed checked expressions with the Monkey
   interpreter. An unsafe precondition is a violation. A safe false one
   excludes that input. Otherwise check arithmetic safety, `--prove` and
   `ensures` on the actual return value.
3. Independently parse and evaluate the generated SMT-LIB definitions and
   final assertion at **each** assignment, without Z3 or the encoder's
   expression helpers. Use mathematical integers and Euclidean `div`.
   A zero divisor gives an unknown value, never an arbitrary integer. A
   guard can make it irrelevant; an indeterminate assertion fails the check.
4. Require identical violation bits on every assignment. Compare the
   resulting SAT/UNSAT decision to Z3's. For SAT with parameters require a
   complete `get-value` tuple matching an actual violating assignment.
   In the Go API, pass `crosscheck.Evidence{Query: q, Result: result}` to
   `crosscheck.Check` with the context, checked source and options. It returns
   the assignment count on agreement, including SAT. Check
   `result.Status == verify.Verified`
   separately before reporting a proof.

## Limits and trust

- One immutable monomorphic top-level function. Eager immutable `Bool`,
  `i8`, `u8`, `i16` and `u16` parameters, at most 65,536 assignments before
  preconditions. Zero parameters give one assignment.
- Bool and integer expressions, literals, parameter reads, `if`/`else`,
  `!`, `&&`, `||`, comparisons, checked `+`, `-`, `*`, `/`, `%`, expression
  statements and inline contracts. No calls, external predicates, local
  declarations, explicit returns, mutation, loops, recursion, bitwise
  operations, floats or aggregates, even in dead branches.
- Only the emitted scalar `QF_NIA` syntax and ordered Z3 value format are
  accepted. Refuse SMT term nesting beyond 64, numerals longer than 40
  digits or computed magnitudes exceeding 4,096 bits. No contract quality
  probes: an empty precondition can still give a vacuous proof.
- This checks the main query's meaning, not its byte identity, unused
  intermediate values, fault classes, a Z3 proof trace, or all future
  translations. It trusts the checked AST and types, literal fitting,
  interpreter, checker and Go runtime. It is independent of the Lean
  compiler model and does not prove the verifier implementation correct.

Run the tests, including actual SAT, UNSAT and a deliberately mistranslated
increment for which Z3 correctly reports UNSAT but the checker rejects
`x = 255`:

```sh
MONKEY_REQUIRE_Z3=1 go test -count=1 -v ./src/verify -run TestZ3CrossCheck
go test -count=1 ./src/verify/crosscheck
```
