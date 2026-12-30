# Checking compiler translations and Go helpers (#557, #560, #562)

Does lowering preserve **the returned value or the first error**?
With [checked i64 arithmetic](../../docs/reference/fixed-numeric.md) at
`x = 9223372036854775807`, `(x + 1) + (1 / 0)` overflows. Swapping the
operands reports division by zero. Discarding `x + 1` in `(x + 1) * 0`
loses an observable failure. No [function contract](../parser/CONTRACTS.md)
restricts the inputs in these comparisons.

The [scalar corpus](../conformance/scalar.go) contains 16 named functions
and 12 generated branch/operand combinations. Each takes one immutable
`i64`. The grammar covers integer and boolean literals, `x`, addition,
multiplication, negation, division toward zero, `<`, `==` and `if`.
Five [lookup functions](lookup_test.go) also use one-dimensional `.get`
on literal arrays of i64 constants and return `Option<i64>`. A missing
element, `Some(0)` and a failed index computation are distinct. The fixtures
exclude mutation, I/O, loops, recursion, general calls and unchecked
execution. This follows the approach of
[Rattle's expression compiler](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/exprc/README.md).

## Evidence and assumptions

| Check | What it establishes | What it trusts |
| --- | --- | --- |
| [Checked execution](../conformance/scalar_test.go) | Interpreter and VM agree on 28 × 9 scalar observations, including diagnostic locations. The lookup harness adds 5 × 14. | Shared helpers can make the same error in both engines. |
| [Z3 and LLVM](translation_test.go) | Searches all signed 64-bit inputs for a mismatch between each scalar function and its actual `@fn0` after `opt -S -passes=mem2reg`. | The checked AST, source encoder, LLVM validation and promotion, the restricted IR reader, division convention, entry wrapper and fault helper. |
| [Native replay](replay_test.go) | ORC and linked AOT agree with the Interpreter and VM at each original witness. Wrong translations must change the result on both native paths. | The local toolchain. Error PCs on the original map to columns. SMT compares error classes. Replacement programs have different source maps. |
| [Z3 and Option](lookup_test.go) | Proves the result for every index into `[10,0,30]` by enumerating both spellings of each valid position. Finds witnesses for three changed functions. | The existing Monkey encoder. This check does not lower Option to LLVM or read Go code. |
| [Direct Lean](testdata/lean/Scalar.lean) | Proves the model compiler preserves the value or fault for every expression, input, initial stack and continuation. Proves when lookup returns None and which element both index forms select. | Source and machine models share primitives. The Go projection, implementation of the compiler, VM and native binaries remain outside the induction proof. |
| [Code Proof Flight](testdata/flight/Properties.lean) | Proves properties of four functions translated from the current Go sources. | The extraction and 64-bit normalization below, the pinned Go frontend and its Lean semantics. |
| [Array reads and Option](testdata/flight/Storage.lean) | Proves the value, presence bit and constructed result for all signed indices into valid snapshots. | Flight for `Position`; a separate, restricted Go AST projection for the reads, boxers and Option path. |
| [Breeze LHL](testdata/breeze/Counterexamples.lean) | Proves `¬ Holds` for 10 deliberately changed programs at given witnesses. | A hand encoding for each case, explicit i64 bounds, fault codes and Option tags. The library does not discover those inputs here. |

The [source comparison](first_fault_test.go) uses the verifier's value
and safety terms. On an unsafe path, it checks left before right, then
the operation. A conditional checks its condition and only the selected
branch. The [target reader](llvm_test.go) follows both edges with their
predecessor-specific `phi` values and interprets checked intrinsics as
wrapped values with overflow bits. It models the emitted guarded `sdiv`
immediately before a terminator. Reaching division by zero or
`INT64_MIN / -1` in that instruction is invalid LLVM, distinct from any
Monkey value or checked fault. Two missing-guard tests use only SMT.
Never execute those invalid modules. Unknown instructions, unvisited
blocks, expansion limits, timeouts and solver `unknown` cannot pass.

The [Lean harness](lean_test.go) projects the checked AST, reads the actual
bytecode, removes the terminal `Return` and converts forward jumps to
relative skips. Array construction retains element pushes and the pack
count. Lean checks `compile tree = emitted` by `decide` for 33 originals
and three changed lookups. Executable `#guard` checks cover 322 original
observations and the three additional witnesses. This distinguishes
compiler correctness in the model from finite agreement with execution.

## From Go source to Lean

The [Flight adapter](flight_test.go) isolates the selected top-level
functions without package state. It keeps `At` and `Position` together,
uses Go's type checker to validate `At<int64>` and substitutes only uses of
its bound type parameter. It inlines `math.MinInt64` and `math.MaxInt64`,
maps predeclared `int64` to `int` on a 64-bit target and erases value-preserving
casts between those types. The calls to `len` and `Position` remain in
the program. Other calls and conversions are rejected. The pinned `gotolhl` analyzer
generates the Lean functions afresh. This uses the Go analyzer and
interpreter directly with the project's Go toolchain. It does not run
the upstream Linux Go 1.27.2 conformance oracle or automated proof search.

| Go declaration | Lean postcondition |
| --- | --- |
| [validArity](../typecheck/calls.go) | Accept exactly counts at least the minimum and at most the maximum, with a negative maximum denoting no upper bound. |
| [Position](../sequence/index.go) | For every representable length `n ≥ 0` and i64 index `i`, return a valid index exactly on `-n ≤ i < n`. Add `n` to negative valid indices. Otherwise return `(0,false)`. Uses the model's `Monkey.position`. |
| [`At<int64>`](../sequence/index.go) | For any slice of i64 values of representable length and any i64 index, return `(v,true)` for `Monkey.lookup = some v` and `(0,false)` for `none`. This includes stored zeroes, empty slices and both extreme indices. |
| [checkedAdd](../evaluator/checked_i64.go) | For every pair of i64 values, the returned sum and success bit match `Monkey.applyOp .add`, including overflow in either direction. |

All four theorems require successful return. The Flight step budget is 32
for arity and 64 for position and addition. For a slice of length `n`,
`At` gets `128 + 2 * (n / 64)` steps using integer division. Flight charges
by blocks of 64 for length and indexing. The proof covers both charges
and rules out an index panic in this model.

### Array reads and Option (#188)

The pinned Flight frontend rejects methods, selectors, type parameters,
`/` and `%`; its values are `int`, `bool` and `[]int`. It cannot directly
check the storage methods (or division in `checkedMultiply`). Instead,
`TestFlightGo` also runs a [read-only projection](storage_lean_test.go).
It matches Go signatures, finds callback literals by enclosing function
and signature, and generates Lean definitions from their current bodies.
It accepts only the listed fields, calls, operators and statement forms.
The `positionRun` adapter calls the same Flight program as `position_spec`.
An invalid load, nil interface method call or unexpected Flight outcome
produces an **outer** `none`; each read theorem requires `some`, even on a
miss. The proof does not replace a failed read with an absent element.

| Kernel-checked statement | Input domain and result |
| --- | --- |
| `Reads.object_checked` | [sequence.At](../sequence/index.go) is projected polymorphically, not via integer IDs. For any slice of representable length and any `Int64`, `At[object.Object]` returns the selected interface and `true`, including a present nil, or `(nil,false)`. |
| `Reads.array_checked` | [Array.At](../object/array.go) returns the same pair as indexing the logical contents. [Flat and Chunked](../arraystore/store.go) use the slice and the concatenation of the blocks, respectively. The directory proof derives both loads by induction, using Go's truncating division and remainder. [Hybrid and typed storage](../object/array_storage.go) select the active store and apply its box function on a hit. [Views](../object/array_slice.go) select `take length (drop offset base)`; the proof rules out signed offset overflow. |
| `Reads.boxes_checked` | Separately checks invocation of the boxed identity and packed callbacks, including the primitive constructors and [FromInt64](../fixedint/value.go) on the u8 path. Covers every i64, f32/f64 bit pattern and byte (nonnegative low limb, zero high limb, U8 descriptor). No float arithmetic or pointer identity is inferred. |
| `Reads.newSome_checked`, `Reads.lookup_checked` | [NewSome](../object/option.go) rejects nil and the legacy Null tag. [arrayAt and presentElement](../builtin/collection_lookup.go) return a non-nil empty Option on a miss, the legacy error on a present nil/Null, or a present Option with the unchanged payload, including Unit or a stored None. |

The four policies share `Array.At`: boxed uses `Elements` directly;
chunked uses boxed hybrid storage; packed uses primitive hybrid storage or
falls back to boxed slots; adaptive reads either before or after promotion.
The theorems quantify over these representations, not a sampled set of
policy flags. Active lengths must be nonnegative and below `2^63`.
Chunk lengths equal the sum of block lengths; blocks have 64 entries
except for a possibly shorter last block. A view has a nonnegative offset
and length within a non-view base. Inactive fields are immaterial.

**Trust boundary.** Neither Go extraction is verified. The new projection
reads the files on disk (not Go overlays) and trusts name and field bindings,
64-bit conversions, value copies, nil and zero values, scalar tags and the
dispatch table.
It abstracts a non-nil interface by an opaque payload and whether `Type()`
returns `NULL_OBJ`. Construction assumes `Type()` returns normally without
side effects, not that every host method does so. It models error class,
not formatting or allocation. The storage theorem is parametric in a pure
total boxer; checking the callback bodies does not prove their installation.
Construction, unboxing, updates, promotion and slicing must establish the
layout and callback invariants; these operations, nil receivers, arbitrary
host code, races, `Get`/`Index` dispatch outside `arrayAt`, the Go compiler,
32-bit targets and distributed binaries are not proved. Keep runtime guards
and the [storage](../arraystore/README.md) and [lookup tests](../builtin/collection_lookup_test.go).

As a sensitivity check, changing the directory quotient to a remainder,
dropping the view offset, inverting `hybrid.At`'s branch, putting the
nonnegative magnitude in the high limb, testing `Type()` before nil, or
clearing `NewSome`'s present bit each broke a regenerated Lean proof.
Adding an identity `int64(index)` cast in the flat branch passed. These
were separate edits to isolated Go sources read by `TestFlightGo`, not
proofs of inequivalence or tests of compiled mutant binaries.

## Detection and cost

All 28 original LLVM comparisons returned UNSAT. Both native paths
reproduced the seven differences below. `M` denotes `9223372036854775807`.

| Injected change | Input | Original | Changed |
| --- | ---: | --- | --- |
| Ignore overflow in `x + 1` | M | overflow | −9223372036854775808 |
| Replace `(x + 1) * 0` with `0` | M | overflow | 0 |
| Evaluate the unselected addition | M | 0 | overflow |
| Drop the `x == 31415926` branch | 31415926 | 31415927 | 31415926 |
| Change the fault code | M | overflow | division by zero |
| Reverse `(x + 1) + (1 / 0)` | M | overflow | division by zero |
| Remove the zero guard around `41 / x` | 0 | 0 | division by zero |

For `[10,0,30].get(x)`, changing `Some(0)` to None at 1, returning `Some(0)`
at 3, or returning `Some(10)` at 31415926 each produced that exact Z3
witness. Both engines replayed it. Direct Lean checked each changed body
and proved a different result at that input. LHL refuted all ten supplied
examples. An LLVM-only edit cannot invalidate a source-to-bytecode theorem.

A separate experiment edited isolated copies of **Go**, one change at a
time. The table records failures against the same changes, using the
[sequence unit tests](../sequence/index_test.go), the eight
[existing fuzz seeds](../builtin/collection_lookup_test.go), the
[enumeration property](../sequence/position_test.go) with 1,024 Rapid draws
(seed 557), and the regenerated Flight proofs.

| Change in `Position` | Witness `(n,i)` | Unit | Seeds | Property | Flight |
| --- | --- | --- | --- | --- | --- |
| Accept `index <= length` | (3,3) | caught | missed | caught | caught |
| Require `index > 0` | (3,0) | caught | caught | caught | caught |
| Add `length + 1` for negative indices | (3,−1) | caught | caught | caught | caught |
| Return `(0,true)` only for the rare pair | (3,31415926) | missed | missed | missed | caught |
| Expand `+=` to `index = index + int64(length)` | equivalent | passed | passed | passed | passed |

Two further mutations left `Position` intact. One read
`elements[len(elements)-1-position]` and the other returned `(zero,true)`
for a missing position. With `[10,0,30]`, index `-1` then produced `(10,true)`
and index `3` produced `(0,true)`, respectively. The unit tests, fuzz seeds,
property and Flight caught both changes.

The rare change made both engines print `Some(10)` instead of `None`.
The Monkey SMT encoding and direct Lean model do not read that Go helper.
Changing `count <= maximum` to `count < maximum` in `validArity` and
`left > math.MaxInt64-right` to `>=` in `checkedAdd` failed both ordinary
tests and Flight. The witnesses were `(2,1,2)` and `(M-1,1)`. For all eight
inequivalent changes the concrete Flight returns also differed from the
originals. A rejected proof alone would be inconclusive.

One macOS arm64 run used Go 1.27.5, LLVM 23.1.7, Z3 5.5.0 and Lean 4.35.0.
These are illustrative wall times with dependencies installed.

| Check | Observed result | Time |
| --- | --- | ---: |
| Checked scalar conformance | 252 matched | 0.04 s |
| ORC sampling | 0/7 from 32 uniform inputs, 6/7 from eight boundary and ordinary inputs, 7/7 after adding the known rare input | 12.54 s for 574 processes |
| Z3 and LLVM | 28 originals, seven mutations including native replay | 0.88 s + 2.04 s |
| Z3 lookup | One proof and three counterexamples | 0.17 s |
| Direct Lean | Four reported theorems, 36 instruction lists and 325 observations | 1.44 s |
| Flight (before the storage extension) | Four source-derived proofs, frontend and interpreter prebuilt | 6.35 s |
| `TestFlightGo` with the storage extension (separate run, same Go and Lean versions) | Four Flight and five `Reads` reports, frontend and interpreter prebuilt | 7.81 s |
| LHL | Ten manual refutations with a warm library build | 3.12 s |

Keep cheap boundary tests and randomized checks. Z3 adds witness search.
Direct Lean covers composition. Flight adds a check on shared Go helpers,
at the cost of hand-written specifications, proofs and adapters.
Changes to control flow can require updating proof tactics.
Extending the supported Monkey grammar also requires updating the projection,
semantics and any applicable fault and IR readers. LHL duplicated ten
mutants and found no extra discrepancy. Keep it as a comparison fixture.
These injected errors measure detection on this corpus only. No new
production arithmetic or lookup bug was observed.

## Reproduce

Run from the repository root with trusted `opt`, `lli`, `llc`, `cc`,
Z3 and the [pinned Lean](testdata/lean/lean-toolchain) on `PATH`. Set
`TMPDIR` to an absolute directory for temporary outputs. The optional tests skip disabled tools.
Only count an enabled, successful run.

```sh
out=$(mktemp -d "${TMPDIR:?}/monkey-verify.XXXXXXXX")
go test -count=1 ./src/conformance -run TestScalar
go test -count=1 ./src/sequence -rapid.seed=557 -rapid.checks=1024
MONKEY_REQUIRE_Z3=1 go test -count=1 ./src/cli ./src/verify -run Contract
MONKEY_REQUIRE_Z3=1 MONKEY_TEST_TRANSLATION=1 MONKEY_TEST_LEAN=1 go test \
  -count=1 -v -artifacts -outputdir "$out" ./src/verify \
  -run 'Test(ScalarTranslation|Translation|InvalidDivision|DivisionReplay|LLVM|Lean|Lookup)'
python3 src/verify/testdata/replay_inputs.py "$out" > "$out/inputs.csv"
```

The last command uses Python's `Random(560)` and executes the saved IR.
Only run it on trusted artifacts. For the two Code Proof checks set `CP`
to the absolute `skills/code-proof` directory in a separate checkout of
[commit a985584](https://github.com/facebookresearch/code-proof/tree/a9855841611852b50c570ee90a2f27e60556946c).
Use Bash and the same output directory.

```sh
(
  export MONKEY_TEST_GOTOLHL="$out/gotolhl" LEAN_PATH="$out/go-model"
  mkdir -p "$LEAN_PATH/Go/Semantics"
  (
    cd "$CP/semantics/Languages"
    go build -C Go/Frontend/gotolhl -o "$MONKEY_TEST_GOTOLHL" .
    for module in Go/Semantics/{Value,Syntax,Interp}; do
      lean -o "$LEAN_PATH/$module.olean" "$module.lean"
    done
  )
  (cd src/verify/testdata/lean && lean -o "$LEAN_PATH/Scalar.olean" Scalar.lean)
  go test -count=1 -artifacts -outputdir "$out" ./src/verify -run TestFlight
)
(
  root=$PWD
  cd "$CP/breeze/lean"
  lake build LHL.Notation LHL.Interp.Entry LHL.WfCheck
  lake env lean -DwarningAsError=true "$root/src/verify/testdata/breeze/Counterexamples.lean"
)
```

[Verification CI](../../.github/workflows/verification.yml) saves source,
promoted IR, SMT-LIB, results, witnesses and replay files. [Lean CI](../../.github/workflows/lean.yml)
saves `Cases.lean`, `Flight.lean` (including generated reads and boxers),
normalized Go functions and proof logs. `TestFlightReadSource` alone checks
projection and rejection cases, **not** proofs. For the proofs use the
pinned tools above and require a non-skipped `TestFlightGo` (60 s Lean
timeout, warnings as errors, four Flight and five `Reads` axiom reports).
The harness checks axiom reports against `propext`, `Quot.sound` and,
where required, `Classical.choice`. Rerun after changing the language,
checker, runtime, IR emitter, supported grammar, solver or toolchain.
