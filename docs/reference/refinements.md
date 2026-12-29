# Integer refinements at verification boundaries

A refinement is an opt-in proof obligation on an immutable integer value,
not a nominal type, a cast, a transparent alias, or a runtime guard.
Use ordinary pure unary functions for named predicates:

```text
fn Positive(x:i64)->Bool { x > 0 }
fn Percentage(x:i64)->Bool { x >= 0 && x <= 100 }
fn consume(value:i64)->i64 { value }
fn entry(x:i64)->i64 {
    if x > 0 && x <= 100 { consume(x) } else { 0 }
}
```

The verification client attaches the names to the checked declarations. No
new reserved words or parser changes are required:

```go
checked := engine.AnalyzeTypes("example.mk", source)
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
result := verify.AssessRefinements(ctx, checked, verify.Options{Function: "entry"},
    verify.Refinement{Function: "consume", Parameter: "value", Predicate: "Positive"},
    verify.Refinement{Function: "entry", Predicate: "Percentage"})
```

Omit `Parameter` to refine the result, including early returns. The first
rule above checks each reached call of `consume` in the selected proof;
the second checks every result of `entry`. Both hold. Change the guard to
`x >= 0` and the first fails for zero. Drop the upper bound and the second
fails for an input above 100. The evidence is in `result.Counterexample`;
`result.Inputs` maps solver symbols to source names. As in
[contract search](contract-search.md), a contradictory `requires`, a timeout
and a missing solver do not count as success.

An untrusted argument must satisfy the predicate at the actual call. It is
**not** assumed even at the entry. Only a declared entry `requires` narrows
its domain; a caller must separately establish that requirement. A branch
fact applies only to that path and value. For `let mut y=1; y=x; consume(y)`
the obligation concerns the new `x`, not the old 1. Select an explicit loop
bound to use the verifier's mutable-local model. Only immutable eager integer
boundaries and same-type Boolean predicates are supported. Other arguments,
missing predicate names and rules outside the encoded proof are rejected.

The guarantee concerns only this proof, its bounds and these rules, not
arbitrary future calls. Ordinary checking, interpreter and VM execution do
not run Z3 or enforce refinements. Validate external data at runtime before
using it. See [verification](verification.md) for proof limits.
