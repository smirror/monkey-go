# Checking scalar translations (#560, #562)

The question is whether lowering preserves **the returned value or the first
error**. Under [checked i64 arithmetic](../../docs/reference/fixed-numeric.md),
`(x + 1) * 0` overflows at `INT64_MAX`.
`if false { x + 1 } else { 0 }` returns zero at the same input. Neither
expression assumes a precondition. [Function contracts](../parser/CONTRACTS.md)
answer a separate question about an explicitly restricted input domain.

The [shared corpus](../conformance/scalar.go) has six named functions and
twelve generated branch/operand combinations. Each takes one immutable `i64`
and returns `i64`. The grammar covers integer and boolean literals, `x`,
`+`, `*`, integer `<` and `==`, and `if`. There is no mutation, I/O, loop,
recursion, call inside the body or unchecked execution. The approach follows
[Rattle's expression compiler](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/exprc/README.md)
with Monkey's checked arithmetic.

## Evidence and assumptions

* **Interpreter and VM** run 18 × 9 inputs through the ordinary checked
  [conformance harness](../conformance/scalar_test.go). It compares diagnostics
  including locations, as well as values. Both engines can share a bug.
* **Z3** looks for one differing outcome for each function over the entire
  signed 64-bit input range. The [source side](translation_test.go) reuses
  the verification encoder. Its safety flag can only mean overflow on failure
  in this fragment. The [target reader](llvm_test.go) follows both paths of
  the actual `@fn0` from `jit.Lower` after `opt -S -passes=mem2reg`. It
  interprets checked arithmetic as a wrapped result and an overflow bit,
  follows predecessor-specific `phi` operands, and distinguishes `ok(n)`
  from `fault(k)`. It trusts LLVM validation, promotion, the JIT fault helper
  and entry wrapper. Unknown operations, unvisited blocks, path exhaustion,
  solver errors, timeouts and `unknown` cannot pass. This is a reader for the
  emitted subset only. A different emitter or LLVM printer may require updates.
* **Native replay** binds the witness at the entry call of the same module.
  [ORC and linked AOT](replay_test.go) must agree with each other and,
  for the original, with the Interpreter and VM. Fault PCs on the original
  map to the operator column in the single-line source. Z3 compares error
  classes only. The replacement programs can have different source maps.
* **Lean** checks [`compile_correct`](testdata/lean/Scalar.lean) for every
  expression in the model, `Int64` input, initial stack and continuation.
  On success the machine pushes one value and continues. On failure it stops
  with the same fault. The two interpreters share the primitive operations.
  `checked_exact` justifies conversion of an in-range mathematical integer.
  [The Go test](lean_test.go) projects the checked AST and decodes each
  actual function body, removing the terminal `Return` and converting forward
  PCs to relative skips. For each fixture Lean checks `compile tree = emitted`
  by `decide`. An executable `#guard` compares both models with the 162
  observations. The Go projection, parser, checker, compiler, VM, LLVM
  optimizations and distributed binary remain outside the theorem.
* **Code Proof comparison** uses the pinned [Breeze LHL library](https://github.com/facebookresearch/code-proof/tree/a9855841611852b50c570ee90a2f27e60556946c/skills/code-proof/breeze/lean)
  directly. [Five refutations](testdata/breeze/Counterexamples.lean) prove
  `¬ Holds` at supplied inputs for hand-written programs. The encoding must
  supply i64 bounds and explicit error codes because LHL uses unbounded
  integers here. The correspondence with Monkey is manual. This experiment
  uses neither automated proof search nor a Monkey frontend for Code Proof.

## Results and decision

The original 18 translations had no counterexample. The following differences
were deliberately introduced in copies. Both native execution paths reproduced
each solver witness. `M` is 9223372036854775807.

| Injected change | Input | Original | Changed |
| --- | ---: | --- | --- |
| Ignore overflow in `x + 1` | M | overflow at column 22 | −9223372036854775808 |
| Replace `(x + 1) * 0` with `0` | M | overflow at column 23 | 0 |
| Evaluate the unselected addition | M | 0 | overflow |
| Drop the `x == 31415926` branch | 31415926 | 31415927 | 31415926 |
| Change the fault code | M | overflow at column 22 | division by zero |

A local run used macOS arm64, Go 1.27.5, LLVM 23.1.7, Z3 5.5.0 and
Lean 4.35.0. Times are illustrative wall times for individual checks,
excluding downloads and Go compilation.

| Check | Observed result | Time |
| --- | --- | ---: |
| Interpreter vs VM | 162 matched, neither runs mutated LLVM | 0.05 s |
| ORC input sampling | 0/5 from 32 uniform inputs, 4/5 from eight boundary and ordinary values, 5/5 after adding the known rare input | 15.0 s for 410 processes |
| Translation checks | 18 originals, five counterexamples including native replay | 1.13 s + 3.66 s |
| Direct Lean | Compiler theorem, 18 instruction lists and 162 observations | 4.37 s |
| LHL | Five manual counterexamples checked | 12.7 s library build, about 1.3 s warm |

The rare input is deliberately included in the regression corpus. These
counts apply to these seeded mutations only. Replacing the projected bodies for the discard, skip and rare
cases also failed both Lean checks. Shortening the model compiler's false
jump by one instruction broke the induction proof. LLVM-only edits cannot
affect that theorem.

Keep boundary tests for fast feedback, Z3 for finding inputs and direct
Lean for reasoning about composition. Keep LHL as a comparison fixture.
It required duplicating all five cases and found no additional failure.
Before adding more syntax, distinguish division by zero from overflow on
the source side and check competing failures in evaluation order. Extending
the grammar requires updating the source whitelist, operational semantics,
instruction projection and IR reader together. Rerun after changes to the
language rules, checker, emitter, VM, solver or toolchain. No proof here
authorizes removing a runtime check.

## Reproduce

Use a fresh output directory, a trusted LLVM toolchain (`opt`, `lli`, `llc`),
`cc`, Z3 and the [pinned Lean](testdata/lean/lean-toolchain) on `PATH`.
Ordinary builds do not invoke these checks. The tests skip disabled tools.
Only count an explicitly enabled, successful run.

```sh
out=$(mktemp -d)
go test -count=1 ./src/conformance -run TestScalarConformance
MONKEY_REQUIRE_Z3=1 go test -count=1 -v ./src/parser -run TestDraftContract
MONKEY_TEST_TRANSLATION=1 MONKEY_TEST_LEAN=1 go test -count=1 -v \
  -artifacts -outputdir "$out" ./src/verify \
  -run 'Test(ScalarTranslation|Translation|LLVM|Lean)'
python3 src/verify/testdata/replay_inputs.py "$out" > "$out/inputs.csv"
```

The last command is an optional sampling control with Python's
`Random(560)`. It executes the saved IR. Only run it on trusted artifacts.
Under `$out/_artifacts` each case records the Monkey input, emitted and
promoted IR, SMT-LIB, solver result and any native replay. `Cases.lean`
contains the proof and projected fixtures. `proof.log` records the axiom
sets, `propext` and `Quot.sound` for `checked_exact`, plus
`Classical.choice` for `compile_correct` and the LHL refutations.

For LHL, check out Code Proof commit
`a9855841611852b50c570ee90a2f27e60556946c` in a separate directory.
From its `skills/code-proof/breeze/lean` directory run the following
with `MONKEY_ROOT` set to the absolute path of this checkout.

```sh
lake build LHL.Notation LHL.Interp.Entry LHL.WfCheck
lake env lean -DwarningAsError=true "$MONKEY_ROOT/src/verify/testdata/breeze/Counterexamples.lean"
```

[Verification CI](../../.github/workflows/verification.yml) saves the
translation evidence and tools used. [Lean CI](../../.github/workflows/lean.yml)
checks the pinned library hashes and saves both proof logs. See the run
for the exact revision, platform and durations.
