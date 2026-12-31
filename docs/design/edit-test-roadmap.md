# Which tests should run after an edit?

A change from `x + 1` to `x + 2` can leave a function's type unchanged.
Its callers may not need another type check, but tests that observe the
result still need to run. A change to a file the function reads can require
the same tests even when no Monkey source changed.

These five proposed goals for [#188](https://github.com/smirror/monkey-go/issues/188)
separate those decisions. **Start with #659.** Work on #661 and #667 can
proceed independently. Use #659 for #663, then use the fixed inputs from
#663 to exercise #664. The linked issues define acceptance; this plan does
not enable test skipping.

## 1. Explain a function's external dependencies — [#659](https://github.com/smirror/monkey-go/issues/659)

Start with built-ins. Distinguish file reads and writes, standard streams,
time, randomness, writes to captured state, arithmetic failure and unknown
calls. A local assignment is not a write to a captured variable. Use the
definition identities from [#660](https://github.com/smirror/monkey-go/issues/660)
and propagate summaries through recursive calls until they stop changing.

**Proof:** Change only a callee to read a file. Query the caller's updated
summary and the call path explaining the read. Cover callbacks, lazy
arguments, `defer`, module initialization, short-circuiting and division by
zero. Unknown calls must not appear pure. A summary neither grants access
nor proves that deleting a call is safe.

## 2. Turn engine disagreements into small tests — [#661](https://github.com/smirror/monkey-go/issues/661)

Generate bounded, well-typed expressions using integer boundaries,
comparisons, branches and short-circuit evaluation. Compare engines using
[#658](https://github.com/smirror/monkey-go/issues/658). Include the known
counterexample from [#560](https://github.com/smirror/monkey-go/issues/560)
and inject the old incorrect transformation in a test build.

**Proof:** Report detection rate, reduction in example size and elapsed time.
Save the seed, generator version, original source, reduced `.mk` and run
settings. Replay must reproduce the same disagreement on the same supported
paths. Type errors, unsupported paths and timeouts are not successful
reductions. Bound PR runs, run longer searches separately and promote
confirmed counterexamples to ordinary conformance tests.

## 3. Detect missing built-in methods before runtime — [#667](https://github.com/smirror/monkey-go/issues/667)

Start with `map` and `filter`. Define their names, receiver types, arities
and engine support once. Check each consumer against that definition while
keeping inference, execution and user-defined methods separate.

**Proof:** Deliberately omit one registration in a test fixture. The check
must name the missing method, receiver and consumer. Compare successful
calls and invalid arguments for every supported receiver in the VM and
Evaluator. List unsupported verifier cases explicitly.

## 4. Replay external inputs and compare effects — [#663](https://github.com/smirror/monkey-go/issues/663)

Use #659 to identify inputs. Give each engine a fresh session with its own
copy of arguments, input stream, virtual files and clock. Keep host permission
checks. Never silently use the real host for an unsupported input.

**Proof:** Run a program that writes, fails and performs deferred cleanup.
Compare ordered reads, writes, output, failure and final file contents.
Repeat to detect leaked state or duplicate writes. Change only a virtual file
and show that the previous result cannot be reused. Report unsupported
randomness and AOT I/O separately from passing comparisons.

## 5. Audit test selection against the full suite — [#664](https://github.com/smirror/monkey-go/issues/664)

Combine #660's transitive dependencies with #659's effect summaries. Include
initializers, macros and external inputs. The decision is independent of
[#666](https://github.com/smirror/monkey-go/issues/666) cache hits. Distinguish
engine, compiler and runtime versions, CPU, optimization, permissions and
fixed inputs. Never transfer a VM pass to AOT.

**Proof:** First record the proposed selection and its reasons **while running
all tests**. Compare body-only edits, test addition and deletion, changed
files and profile switches. Always rerun failed or interrupted tests and
those with unknown dependencies or uncontrolled inputs. A missed failure
must disable reuse and save a reproducer. Report misses, candidate test
counts and wall time separately: a smaller candidate set is not a measured
speedup. Require zero misses on the recorded sequence before enabling any
skips. Keep a force-all option and run the full suite for releases.
