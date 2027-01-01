# Edit impact: measuring full rebuilds before reuse (#660)

This is a **shadow measurement**, not an incremental compiler. Nothing is
skipped. Each state gets a new checked frontend, module graph, compiler and VM.
REPL append costs do not answer what happens when an earlier definition changes.
Neither the CLI nor the language has a new mode or a new dependency.

## Decision for #666

Start with **module-level reuse of checked results** within one process. Keep
bytecode eligibility separate. This is a choice of first experiment, not a
measured cache speedup. On this project, checking dominated the median phase
cost (242 µs vs 71 µs preparation and 38 µs compilation). After either body
edit, the module graph already identifies four of five modules as candidates to
avoid rechecking. The finer graph spares work *within* the edited module, but
its median tracking cost was 42.5 µs and 38,888 allocated bytes, versus
18.0 µs and 4,744 bytes for modules. Total times overlap: compare the isolated
tracking phase rather than claiming a win from any single wall-time pair.

The next step is to compare each reuse attempt with a clean rebuild. Require
current locations even for trivia edits, fresh initialization, and a cold
fallback for rejected or ambiguous input. Revisit definition-level reuse for
large, frequently edited modules when the additional work it can avoid exceeds
its indexing, validation and storage costs. This fixture cannot establish that
crossover or predict filesystem, long-running VM or cold-process performance.

## Reproduce

From the repository root with Go and Python 3, in a shell with `pipefail`:

```sh
set -o pipefail
go test -count=1 ./src/internal/editimpact ./src/engine
GOMAXPROCS=1 MONKEY_EDIT_SAMPLES=30 go test -count=1 -v ./src/engine -run '^TestEditCost$' | python3 scripts/edit_cost.py
```

To inspect individual decisions, keep the `go test -v` output and look for
`EDIT ` lines. Each JSON row includes the edit, iteration, state, mode, typed
result or located error, reached phases, actual targets and (when tracking)
the IDs and reasons for predicted rechecking and execution impact.
`MaySkipCheck` lists the remaining units explicitly. `cold`
means no previous graph. `rejected` means no trustworthy new graph: do not
infer savings from empty lists. The next accepted build starts cold.

## Identity and dependency rules for #659 and #666

`src/internal/editimpact` operates on one accepted `typecheck.Result` and its
checked module snapshots. The module key is the canonical logical path within
one project, **not** a diagnostic filename, absolute host path or namespace
object ID. The entry is supplied explicitly. A top-level definition key is
that path plus its declared name. `$init` represents import and export assembly,
initialization and top-level expressions. Sharing this key scheme requires the
same project root and namespace rules; these keys alone cannot authorize reuse.

- Join references to declarations using the current analysis's `BindingID`.
  Only then translate to project keys. Source positions, slots and transient
  binding numbers are not cross-edit identities. A local, parameter or nested
  function belongs to its enclosing declaration, never a separate reusable
  top-level namesake. Imported members use the checked namespace path.
- A leading comment can move all diagnostics without changing semantic keys.
  Always refresh locations from the current source. A declaration inserted
  earlier can change initialization without renaming later functions. A rename
  is deletion plus addition; reappearance after absence is a new addition, not
  resurrection of an old result. Duplicate or missing identities cannot justify
  skipping work.
- Walk reverse edges from **both** graphs with a visited set. This retains lost
  edges and terminates on mutual recursion. A changed ordinary function body
  needs checking; its transitive callers can observe a new result even with an
  unchanged signature. A changed signature or dependency can require callers
  to be checked again. `Run` denotes possible observable impact, not permission
  to cache or elide effects. `Check` is a conservative candidate set, not a
  count of actual checker invocations.
- Constants, macro expansion, specialization, layout and inlining can expose
  implementation details to consumers. They therefore propagate checking too.
  The graph tests include explicit inline dependencies; this frontend supplies
  no optimizer inlining provenance. Do not infer independence of optimized code.
  Macros are detected before relying on expanded syntax. When correspondence
  or dependencies are unknown, invalidate broadly rather than approximating by
  spelling. This experiment targets simple scalar functions with direct imports,
  not arbitrary macro-generated, nominal or higher-order code.

## Workload and units

`src/engine/edit_fixture_test.go` fixes a five-file diamond. Entry calls the
separate `left.value` and `right.value` functions. Both use `shared.bump`,
only left uses `leaf.scale`, and only right calls `shared.offset`. Two files
also contain a private `stable`. Every series starts from the same inputs,
applies one edit, then restores the original files. No change and a leading
comment yield `i64:32`; leaf and shared body edits yield `i64:42` and `i64:34`.
Changing `offset`'s public parameter to `String` rejects the call at
`right.mk:2:40`. A separate regression shifts only that diagnostic to `3:40`.
Restoring the project removes the error.

The three modes rotate within each iteration. All perform the same full
rebuild. `off` has phase instrumentation but no dependency snapshot; `module`
indexes checked imports and exported signatures directly; `definition` indexes
resolved bindings. `TestEditProject` also compares against uninstrumented
execution. Timing and allocation passes rebuild independently. Phase boundaries
pause a parent check while importing, then resume it. Counts are distinct source
units reached, not the number of transitions. Source load reads a memory-backed
provider, not a cold filesystem; setup includes creating the type session.
Parse includes preparation and expansion; check includes resolution, module
layout and interpreter lowering performed by the checked loader. Compile counts
the entry and emitted module plans. Startup is one VM validation, initialization
and run to completion. Track is one snapshot and comparison per accepted build.

Wall time includes phase transitions but excludes fixture creation, comparison
of repeated observations and JSON output. Phase allocations are deltas of Go's
process-wide `TotalAlloc`, **not peak RSS**. They omit meter bookkeeping between
phases and may include background work. They are collected in separate passes
so `ReadMemStats` does not time the pauses it induces. Failed type checks never
reach code generation, execution or tracking. Missing phases are not zeroes.

## Recorded run

Commit `290ae5e88b56279c4fc8310c7037ced720246da3`, macOS 27.3.1 arm64,
Apple M4 Pro, 64 GiB, Go 1.27.5, Python 3.15.3. After one unreported warm-up
pair per mode, 30 iterations × 5 edits × 3 states × 3 modes produced 1,350
paired observations (2,700 fresh builds). The command above emits exact ns
and byte summaries; times here are µs rounded to one decimal. Median is the
middle pair's mean and p95 uses nearest rank. No outliers were removed.

An earlier run at `2e5fa8616831d9b53ab7b8d37a22eca3d3ace8dc` gave tracking
medians of 16.8 µs / 4,744 B (module) and 38.2 µs / 38,864 B (definition).
After simplifying trace inputs and graph traversal, all 1,350 results, phase
counts, affected IDs and reasons matched that run. The tables below are from
the repeat, not a mixture of the two revisions.

### Edited states: full rebuild including tracking

| Edit | Tracking | Before p50 | Edited p50 | Edited p95 | Restored p50 | Edited bytes p50 |
|---|---|---:|---:|---:|---:|---:|
| none | off | 460.1 | 319.5 | 709.9 | 464.7 | 578704 |
| none | module | 421.8 | 496.0 | 729.1 | 438.4 | 582984 |
| none | definition | 459.9 | 453.4 | 715.9 | 448.0 | 616736 |
| comment | off | 351.4 | 518.3 | 724.8 | 370.5 | 578704 |
| comment | module | 439.5 | 398.6 | 670.8 | 348.7 | 582984 |
| comment | definition | 505.6 | 492.3 | 709.2 | 444.5 | 616736 |
| leaf | off | 425.3 | 419.1 | 735.1 | 422.4 | 578704 |
| leaf | module | 360.8 | 511.9 | 705.3 | 369.3 | 583912 |
| leaf | definition | 559.8 | 491.1 | 697.1 | 516.5 | 618400 |
| shared | off | 401.3 | 459.6 | 613.3 | 462.6 | 578704 |
| shared | module | 437.6 | 429.0 | 660.5 | 473.8 | 584008 |
| shared | definition | 415.5 | 522.9 | 781.3 | 402.5 | 618528 |
| public | off | 475.5 | 302.6 | 589.3 | 470.0 | 565240 |
| public | module | 490.8 | 290.5 | 643.1 | 406.1 | 565240 |
| public | definition | 466.0 | 424.1 | 575.0 | 416.6 | 565240 |

### Actual work per build

Each cell reports **targets per build / median µs / median allocated bytes**.
Successful rows pool the four accepted edits (120 builds per mode). Rejected
rows cover the public type edit separately (30 builds per mode). **Zero units
were skipped** in any mode. The tracking target is one graph of 5 modules or
13 declaration/initializer nodes; the dash means tracking was disabled.

| Successful phase | Off | Module | Definition |
|---|---:|---:|---:|
| setup | 1 / 0.6 / 800 | 1 / 0.5 / 800 | 1 / 0.5 / 800 |
| load | 5 / 0.3 / 0 | 5 / 0.3 / 0 | 5 / 0.3 / 0 |
| parse | 5 / 71.4 / 108144 | 5 / 62.2 / 108144 | 5 / 64.6 / 108144 |
| check | 5 / 242.3 / 414688 | 5 / 301.0 / 414688 | 5 / 261.3 / 414688 |
| compile | 5 / 37.8 / 51240 | 5 / 40.4 / 51240 | 5 / 40.7 / 51240 |
| startup | 1 / 7.9 / 3832 | 1 / 8.1 / 3832 | 1 / 7.8 / 3832 |
| track | — | 1 / 18.0 / 4744 | 1 / 42.5 / 38888 |

| Rejected phase | Off | Module | Definition |
|---|---:|---:|---:|
| setup | 1 / 0.5 / 800 | 1 / 0.4 / 800 | 1 / 0.6 / 800 |
| load | 5 / 0.4 / 0 | 5 / 0.4 / 0 | 5 / 0.4 / 0 |
| parse | 5 / 67.8 / 127536 | 5 / 68.9 / 127536 | 5 / 80.4 / 127536 |
| check | 5 / 229.2 / 436904 | 5 / 219.2 / 436904 | 5 / 301.4 / 436904 |

Tracking runs after VM execution, so differences in earlier phase times cannot
be attributed directly to tracking. Even on rejection, where no mode builds a
graph, check medians span 219–301 µs. This variability is why the decision
uses the isolated tracking phase and affected units, not total time alone.

### Predicted impact, not measured savings

| Edit | Module checks avoidable | Finer checks avoidable | Modules affected at run time | Finer nodes affected at run time |
|---|---:|---:|---:|---:|
| none / comment | 5/5 | 13/13 | 0/5 | 0/13 |
| leaf body | 4/5 | 12/13 | 3/5 | 6/13 |
| shared body | 4/5 | 12/13 | 4/5 | 8/13 |
| public type | no reuse | no reuse | rejected | rejected |

These are different units, not equal-cost percentages. `leaf.scale` affects
`left.value` and `main.total` but not `right.value`. `shared.bump` affects both
branches and the entry. Each of these functions also affects its module's
`$init`. Both private `stable` functions are unaffected. With an invalid public
edit we make no claim about the minimal set: full checking reports the error
and restoration rebuilds all units.
