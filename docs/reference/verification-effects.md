# Contracts for captured state and console I/O

`verify.BuildWithEffects` is an opt-in Go API for checking **one call** of a
checked top-level function. It adds observations to the [ordinary verifier's
contract](verification.md#preconditions-and-postconditions), not to the Monkey
function signature. It does not create a public reference type or execute
Monkey code. `verify.Build`, `BuildWithModules`, the CLI and both execution
engines are unchanged.

## Ticket dispenser

The dispenser prints the current ticket, advances its captured counter and
returns the new counter. The caller must leave room for one increment.

```monkey
let mut nextTicket: u8 = 40
fn issue() {
    print(nextTicket)
    nextTicket += 1
    nextTicket
}
fn room(before: u8) { before < 255 }
fn issued(before: u8, after: u8, printed: u8, result: u8) {
    printed == before && after == before + 1 && result == after
}
let first = issue()
let second = issue();
(first, second, nextTicket)
```

The example prints `40` and `41` on separate lines and returns `(41, 42, 42)`.
The proof does not assume `40`: it covers every entry value below `255`.
Omitting `Requires` admits overflow at `255`, even though the initializer
and these two calls never reach it.

With the block as `source` and a deadline on `ctx`, use:

```go
checked := engine.AnalyzeTypes("tickets.mk", source)
q, err := verify.BuildWithEffects(checked, verify.Options{
    Function: "issue", Requires: "room", Ensures: "issued", MaxLoopIterations: 1,
}, verify.EffectContract{Capture: "nextTicket", AssumePrintSuccess: true})
if err != nil { return err }
r, err := verify.Solve(ctx, q)
if err != nil { return err }
if r.Status != verify.Verified { return fmt.Errorf("%s: %s", r.Status, r.Counterexample) }
```

## Confirm a reservation

This function reserves seats only on an empty line (press Enter) and prints
the remaining capacity. An input error or end of file is not confirmation.

```monkey
let mut seats: u8 = 3
fn reserve(count: u8) {
    let reply = input()
    let enter = match reply { Ok(Some(line)) => line == "", _ => false }
    let accepted = enter && count <= seats
    if accepted { seats -= count }
    print(seats)
    accepted
}
fn reserved(count: u8, before: u8, reply: Result<Option<String>, String>,
            after: u8, printed: u8, result: Bool) {
    let confirmed = match reply { Ok(Some("")) => true, _ => false }
    printed == after && result == (confirmed && count <= before) &&
        (if result { after + count == before } else { after == before })
}
let accepted = reserve(2);
(accepted, seats)
```

With an empty line on stdin this prints `1` and returns `(true, 1)`. With
EOF, denied input or any other line it prints `3` and returns `(false, 3)`.
Use the same analysis and solver calls with:

```go
q, err := verify.BuildWithEffects(checked, verify.Options{
    Function: "reserve", Ensures: "reserved", MaxLoopIterations: 1,
}, verify.EffectContract{Capture: "seats", Input: true, AssumePrintSuccess: true})
```

## Choosing the contract

Select at least one effect. Use `Options.Requires` (optional) and
`Options.Ensures` (required) to name ordinary Bool predicates. Parameters are
positional. Omit unselected slots, not the result (even for `Unit`).

| Predicate | Parameters, in order |
| --- | --- |
| `Requires` | target arguments, entry capture, `input()` response |
| `Ensures` | same sequence, exit capture, `print` argument, target result |

- `Capture` names one visible top-level `let mut` integer or Bool. Its resolved
  binding must be captured by this function. The entry value is a fresh input
  of that type, not the initializer. Reads and assignments share the same
  binding, including through supported branch joins and loop iterations.
  As with [local state](verification.md#bounded-loops-and-local-state), set
  `MaxLoopIterations` (1–32) for assignments, even without a loop.
- `Input` requires an initial immutable `let name = input()` followed by
  another statement. The result must be bound without widening. A single
  arbitrary `Result<Option<String>, String>` models `Ok(Some(line))`,
  `Ok(None)` and `Err(code)`. No prompt, cursor or reader is modeled. Strings
  range over byte sequences, including lines and error codes the runtime may
  never return. Restricting the response in `Requires` is an assumption about
  the environment, not a guarantee that the read will return that response.
- `AssumePrintSuccess` requires one direct `print(value)` statement in the
  outer function body. It records the integer, Bool or String argument **at
  that point**, and assumes `print` returns `Unit`. It does not prove byte
  formatting, delivery or write success. A real writer error can stop the
  call before subsequent updates. Host operations must return without
  interfering with Monkey state.

These are checked builtin identities, not spelling conventions. Additional,
conditional or nested I/O, files, streams, extra mutable captures, calls
through unknown closures and effects in helpers or predicates are unsupported.
The target cannot have inline clauses, early returns or `?`. Leave
`MaxRecursionDepth` at zero. A final value return is allowed. The ordinary
verifier's other type, expression and expansion limits still apply.

## What the solver checks

Only UNSAT verifies the contract. For all valid arguments, entry states and
responses, `Requires` must be safe. Wherever it is true, the body (including
intermediate updates and the printed expression) and `Ensures` must be safe,
no loop cutoff may be reached, and `Ensures` must hold. `Prove` additionally
requires a true Bool result. The solver does not assume the postcondition.
An empty precondition can still give a vacuous proof. `ContractNotes` is for
ordinary contracts, not these extended signatures.

`Query.Inputs` lists the target parameters followed by `before:<name>` and
`input()` when selected. A SAT witness describes the model; it need not be a
reachable program history. Timeout, unknown and errors are not proofs. Use a
deadline: even finding a particular nonempty line in a nested result can be
expensive for Z3. Verification trusts the translation and solver, not an
independent proof certificate.

This is not a proof of initialization, repeated calls, the host or the
runtime implementations. Decisions left open include how to name multiple
or aliased cells across escaping closures, compose calls, specify ordered
I/O traces and partial writes, and expose such contracts in source or the CLI.
