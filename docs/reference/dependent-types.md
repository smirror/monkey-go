# Dependent lengths (isolated experiment)

**Decision: do not add general dependent types or user-defined type-level
computation to Monkey.** Keep the experiment in `src/experiment/dependent`.
Prefer the natural parameters of #595 for fixed shapes and ordinary arrays,
tuples and optional [verification](verification.md) for data-dependent sizes.
Neither of those alternatives gives callers both guarantees below. A future
proposal for computed lengths should be narrower than full dependency and
should address inference for arithmetic and the cost of proof annotations.

## Try append and filter

A **Π** type lets an argument determine a later type. A **Σ** type packages
a value with a second value whose type depends on the first. Here `Vec n`
contains `n` signed 64-bit integers. These are signatures in the experiment,
**not Monkey syntax**:

```text
append : Π n m : Nat. Vec n → Vec m → Vec (n + m)
filter : Π n : Nat. Vec n → Σ k : Nat. Vec k
```

Use the Go constructors with `import d "monkey-go/src/experiment/dependent"`.
Slots start at zero. `Erase` checks the function bodies even when unused,
checks the entry block, and returns ordinary Monkey source only on success.

```go
defs := []d.Pi{d.Append(), d.Filter()}
entry := d.Block{Steps: []d.Step{
    d.Literal{-1, 2}, d.Literal{0, 4},
    d.Call{Function: 0, Args: []int{0, 1}},
    d.Call{Function: 1, Args: []int{2}},
}, Return: 3}
source, err := d.Erase(defs, entry)
```

Slot 2 has type `Vec 4`. Passing `Indices: []d.Index{d.Nat(2), d.Nat(3)}`
to the first call fails: the second argument has length 2, not 3. Slot 3
contains `(2, [2, 4])`. The predicate is fixed to `item > 0`. Equal-length
inputs can yield zero, two or four survivors. The checker never runs the
predicate to discover `k`.

Here is the corresponding runnable Monkey program, with readable names:

```monkey
fn join(x: Array<i64>, y: Array<i64>) -> Array<i64> {
    let mut out = x;
    for item in y { out = out.push(item); };
    out
}
fn positive(x: Array<i64>) -> Tuple<i64, Array<i64>> {
    let mut out: Array<i64> = [];
    for item in x { if item > 0 { out = out.push(item); } };
    (out.len(), out)
}
positive(join([-1, 2], [0, 4]))
```

The dependency is **not** enforced if you edit or call the erased source
directly. The checked interpreter and bytecode VM run the same two ordinary
functions with arities 2 and 1. The length returned by `positive` is data,
not a proof, so the pair survives erasure.

## What the checker establishes

- `Pi` binds Nats by position, then vectors. A call substitutes explicit
  indices or infers them from bare variables in input lengths. It rechecks
  every occurrence, including repeated variables. It does not solve backwards
  from `1 + n`. Definitions may call earlier definitions only.
- `PushFold` checks a proposed accumulator length `F(a,i)` for initial length
  `a` and iteration count `i`. It proves `F(a,0) = a` and
  `F(a,S i) = S(F(a,i))` by induction on `a`. Append uses `F(a,i) = a + i`.
  Returning the first argument, or annotating the fold with just `a` or `i`,
  fails. The rule trusts snapshot iteration and one element added by `push`.
- `Positive` produces a fresh unknown length. `Pack` substitutes the measured
  length in the payload family. Measuring the input but packing the filtered
  vector fails. `Open` binds the witness in the block and projects the typed
  payload. A caller can reuse that length, not equate two independent calls
  or leak the local witness into the function signature. Tests also open
  `Σ k. Vec (1 + k)` and pass `k` explicitly.
- **Definitional equality** reduces `0 + n` to `n` and `S x + y` to
  `S (x + y)`. Thus `append([], xs)` checks at `Vec n`. For symbolic `n`,
  `append(xs, [])` has length `n + 0`, which is stuck. To return `Vec n`,
  use the following step when the append result is in slot 2:

```go
n := d.Var(0)
step := d.Rewrite{Input: 2, At: n, Proof: d.Lemma{Left: d.Add(n, d.Nat(0)), Right: n}}
```

The lemma is a goal, not an axiom. The checker requires equal normal forms
at zero and, on **each** side `G`, checks `G(S k) = S(G(k))` at a fresh `k`.
Applying successor to the induction hypothesis then proves the step. This
incomplete tactic rejects even some true equalities. Transport checks the
source endpoint before replacing the index. `TestDefinitionOrLemma` compares
the erased source and VM instruction bytes against returning `Vec (n + 0)`
without a proof. Neither changes.

Only finite trees of literals, variables and intrinsic addition reduce.
Following #596 (`f4c237b51`), termination alone is not arithmetic safety.
Even a terminating division may trap. `Apply` rejects **all** ordinary calls
without invoking them; neither bounded SMT success nor a function name
allows unfolding. The experiment does not import the separate #596 checker.
It rejects negative literals, overflowing concrete successor counts, more
than 64 Π binders and oversized indices (4,096 reduction visits and a size
guard on stuck sums). It does not prove memory availability, every runtime
limit, content/order, or correctness of the lowering itself. There is no
parser, general recursion, higher-order dependency or arbitrary proof search.

## Alternatives on the same inputs

| Approach | Length information and inference | Checking and runtime representation |
| --- | --- | --- |
| Experiment | Infers both 2s, computes 4, opens a fresh `k` for filter | Checks symbolic bodies and calls. Nat arguments and rewrites erase; arrays and the witness tuple run on the existing VM. |
| Natural parameters (#595, `a467cfd6`) | `Vec<N>` supports equality of fixed shapes, not `N + M` or a runtime `k`. An independent output `K` needs context or explicit arguments. | `join<2,2,4>` works. A wrong input parameter fails statically. `join<2,2,3>` type-checks but fails the record shape guard on construction in both engines. Specializations and shape checks remain. Filter returns an ordinary tuple. |
| Refinements via contracts | No index inference. State `len(r) = len(x) + len(y)` and `r[0] = len(r[1]) ≤ len(x)` as postconditions. The facts do not become types for callers. | The verifier checks the **actual erased loops** with external predicates. Contracts add no VM operations. Z3 proves both for arbitrary elements with each append input of length ≤ 2 and filter input of length ≤ 4. This is not induction. |

The SMT tests require counterexamples for a dropped push, a false witness
and too small a loop bound. A timeout or unknown result is not a proof.
The constant-parameter comparison uses #595's `shape(N)` record and the
same loops, not a simulation of that feature on the base revision.

## Checking time and reproduction

Median of three one-second Go benchmarks on Apple M4 Pro, darwin/arm64,
Go 1.27.5, Z3 5.5.0, `GOMAXPROCS=3`. Each case joins `[-1,2]` and `[0,4]`
then filters. Times exclude running the Monkey program. The Go IR and
source fixtures are prebuilt. The last row includes two Z3 process launches.

| Work per iteration | Median | Range |
| --- | ---: | ---: |
| Parse and check erased Monkey | 245 µs | 171–296 µs |
| Dependent checking and erasure alone | 9.9 µs | 8.6–11.2 µs |
| Dependent checking, erasure and Monkey checking | 277 µs | 269–280 µs |
| #595 parse and check with fixed record shapes | 327 µs | 241–327 µs |
| Check Monkey and build both SMT queries | 1.04 ms | 0.79–1.42 ms |
| Check, build and discharge both queries | 29.5 ms | 27.4–31.0 ms |

The frontend ranges overlap and the record version has different source
and weaker guarantees. Do not infer a ranking from these small fixtures.
The extra index pass is small here; the reason to defer adoption is the
limited inference and proof language, not a demonstrated VM incompatibility.

```sh
export GOMAXPROCS=3 MONKEY_REQUIRE_Z3=1
go test -count=3 -bench BenchmarkLengthChecks -benchmem -benchtime=1s ./src/experiment/dependent
```

The #595 fixture requires that commit locally. From this checkout, run it
against a disposable snapshot, not the current parser:

```sh
(
  set -eu
  area=$(mktemp -d)
  trap 'rm -rf "$area"' EXIT
  trap 'exit 1' HUP INT TERM
  git archive a467cfd6 go.mod go.sum src | tar -x -C "$area"
  cp src/experiment/dependent/testdata/natural_test.go "$area/"
  cd "$area"
  GOMAXPROCS=3 go test -count=3 -bench BenchmarkNatural -benchmem -benchtime=1s natural_test.go
)
```
