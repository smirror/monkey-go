# Recursive return inference (#577)

Baseline: `fbf89d650ab1c51ebf043a3747dc69def2b022d2`. Before the change,
`fn f(n:i64){if n==0{1}else{f(n-1)}};f(2)` yields `i64`, but
`fn f(n:i64){g(n)};fn g(n:i64){if n==0{true}else{f(n-1)}};f(2)`
fails with `identifier not found: g`, even if `f` has an explicit result.
`fn f(n:i64){f(n)};f(2)` fails with `cannot infer type; provide an annotation`.
Returning `[nest(n-1)]` instead of the recursive result in the first example
fails with `incompatible inferred return type`.

## Decision

Adopt the checked group rule in [Functions](../reference/language-spec.md#functions).
The first two examples above now yield `i64` and `Bool`; annotating just `f`
as `->Bool` still yields `Bool`. A direct forwarding loop infers `Never`.
The array example still fails, now naming the declaration and suggesting a
recursive nominal type. `fn f(n:i64)->Bool{1};f(0)` now gets one mismatch
at the literal instead of two (literal and enclosing body). The CLI parity
suite also compares stack traces, escaped local cells and REPL rollback.
The new rule does not extend to methods, cross-module recursion or LSP state.

1. The resolver allocates binding IDs and records argument modes before
   resolving bodies in an eligible run. Only a real forward capture requires
   a runtime group. Both engines install cells before capturing the closures.
2. The checker visits strongly connected components of the capture graph in
   dependency order. Non-cyclic declarations use ordinary inference and
   generalization. Cyclic calls use one monomorphic signature per function.
3. Collect equations once per checking pass, using fresh result variables,
   not speculative `Never` annotations. The second graph is over **result
   variables**, not names: `g(); 1` may capture `g` without returning its type.
   Fixed annotations supply constants; check those bodies against their
   declared results. Defer assignability checks involving open return variables
   until their equations are solved. A use of `f(n)` as an argument or the
   right side of an assignment is not itself evidence for what `f` returns.
   A fresh type variable at a polymorphic call site is different: bind it
   to the symbolic argument so that `id(f())` still returns `R`. Thus a
   forwarding cycle through `id` infers `Never` without a base case, or
   `i64` with an integer base. The argument constraint does not erase the
   result dependency. An unrelated bad declaration does not suppress growth
   diagnostics: skip only equations or uses depending on failed results.
   Check the value of a non-expression block tail (such as `let result="x"`)
   against its expected type at the block boundary. This catches a return
   mismatch even after an earlier error, without rechecking a match arm.
   Check explicit returns and each normal tail against an annotation at
   the exit site, not again at a branch join or local function boundary.
   Only identical constraints at the same source span are duplicates: an
   inner and outer argument can both independently fail a `Bool` context.
   A call with a known signature still checks its result against the use
   site after an argument error. This also applies to a skipped operand.
   Delay overload resolution while an operand depends on an open recursive
   result. In `let x:i64=f()+1`, the annotation constrains the sum, not the
   existence of an exit from `f`. If the operand resolves to `Never`, check
   the other operand without requiring `Never` to equal a provisional result
   such as `Bool` for `<`. Equality needs no overload on a free parameter.
4. Determine normal completion separately. Start with no known exits and
   follow the checked statement list, distinguishing fallthrough from an
   explicit return. Track immutable aliases such as `let again=b` by binding
   ID, including chains and branches whose normal exits all denote the
   same function. Track tuple elements separately, using the same static
   position rules as tuple indexing and destructuring. A mutable binding need not keep its initial target. Combine the alternatives of a branch and respect lazy
   parameters. A call can prevent the next statement from executing even
   when its result is discarded, as in `let x=[n][0]; f(n); 42`. An index
   evaluates the collection and its coordinates in sequence; only a real
   early exit in an operand can bypass the next statement. A newly reachable
   result wakes its callers. Each member changes at most once, so queue
   removals are bounded by the number of members plus capture edges. This
   analysis is conservative about unknown constructs and does not try to
   prove arbitrary nontermination. Unreachable code is still checked.
5. Check the original equations for cycles through a constructor, even
   in unreachable code. Only equations with a nested dependency need this
   additional graph check. Once normal completion is known, collect the
   reachable result terms from checked syntax. Keep explicit returns separate
   from fallthrough: in `if n==0{return 1}; b(n); true`, a non-returning `b`
   leaves only `1`, not `true`. A branch with no fallthrough cannot contribute
   a tail or enable a later return. A function with no exits gets `Never`.
   Rebuild dependencies for changed equations **before** computing solution
   components. Otherwise an unreachable tail could combine distinct results.
6. For a component of union edges every member must include all the others'
   alternatives. Their joint least solution is therefore the union of the
   terms outside the cycle, starting at `Never`. Substitute the result once
   for each member, then check the deferred uses. This keeps `f(f(n))` at
   `Never` without losing an independent base case from a parameter or a
   captured cell. Nested groups forward checks on still-open outer results.
   Each pass reduces each inferred component once. Reject finite expansions
   exceeding 64 KiB of structural type identity rather than publishing an
   approximate result.
7. A returning function can call a non-returning member in a subexpression.
   For instance, `(if n==0{1}else{b(n);true},0)` must use `i64` in the first
   position if `b` never returns. Do not try to repair just the outer type:
   operators, container elements and generic specializations may already
   have used the stale union. Pass the non-returning expression sites (not
   types) to the existing call-mode reconciliation loop. Include enclosing
   strict operands even in bodies with no exits: neither `flag(b(n))` nor
   `b(n)<1` can return `Bool` if eager evaluation of `b(n)` never finishes.
   The reachability worklist may stop at a non-returning statement. After
   convergence the site collector also walks dead statement suffixes, later
   operands, skipped branches, closures and by-name arguments, without
   contributing their returns or fallthrough to the enclosing path. This
   matters for `f(); let x:i64=f()==1`: the comparison cannot produce the
   provisional `Bool`. A real mismatch such as `let x:i64=true` is still an
   error there. Rebuild from the original state, checking all operands
   before using `Never` at each confirmed site. Growth errors
   must not be erased by this substitution. Only a pass
   that independently confirms the same sites can publish a result. The
   existing four-pass limit rejects instability rather than approximating.

## Measurement

Use `src/typecheck/recursive_returns_benchmark_test.go` in both trees. Each
sample includes name resolution and a fresh `typecheck.Check` on a parsed
program. The 64 functions either return `n` independently or form a ring
with only `step0` contributing a concrete base case. On the baseline only,
replace the benchmark's `b.Fatal(result.Diagnostics)` with
`if len(result.Diagnostics) != 63 { b.Fatal(result.Diagnostics) }` to time
**rejection** of the ring (63 missing forward names), not successful checking.
No recursive return iterations run in either baseline case. For the baseline
select `-bench '^BenchmarkRecursiveReturns$/^(independent64|ring64)$'`:
`mixedTuple` is a separate candidate-only check of the extra pass.

```sh
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off
# Build once in each tree with a separate output path.
go test -c -o "$binary" ./src/typecheck
"$binary" -test.run='^$' -test.bench='^BenchmarkRecursiveReturns$' \
  -test.benchtime=100ms -test.cpu=1
```

Apple M4 Pro, macOS 27.3.1, Go 1.27.5 darwin/arm64. Medians of five paired
runs, alternating which binary starts first. Use the baseline filter above
for `-test.bench` in the baseline binary.

| revision | input | µs/op [min, max] | B/op | allocs/op | result |
|---|---|---:|---:|---:|---|
| baseline | independent64 | 438.94 [418.80, 563.60] | 753986 | 7340 | i64 |
| baseline | ring64 | 95.35 [94.33, 96.46] | 206915 | 1273 | rejected before inference |
| candidate | independent64 | 436.57 [415.82, 466.87] | 754034 | 7340 | i64 |
| candidate | ring64 | 727.27 [695.84, 739.44] | 1064239 | 10622 | i64 |
| candidate | mixedTuple | 74.71 [74.36, 75.61] | 123310 | 1512 | i64 |

The independent case has the same allocation count and 48 more bytes per operation
at the median. Time ranges overlap substantially, so the lower median does
not establish a speedup. The ring now pays for checking all 64 bodies
where the baseline stopped during resolution. To count reductions separately
from timing, run the benchmark once per case with `-benchtime=1x -count=1
-covermode=count -coverprofile=...` and `-bench '^BenchmarkRecursiveReturns$/^ring64$'`
(or `independent64`). The profile recorded 64 parameter bindings in `bodyResult`
for both, **0 vs 1** entries into `reduceReturns`, and **0 vs 64** unifications
in its final loop. The separate `markReturnPaths` pass processed **0 vs 126**
queue entries, with **0 vs 64** changes to `canReturn` and **0 vs 64** final
collections of reachable exits. Both 64-function cases take one checking
pass. In contrast, `mixedTuple` checks two functions in two passes: four
parameter bindings, four queue entries, two changes to `canReturn`, two
final collections, four reductions and four unifications.
