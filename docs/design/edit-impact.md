# Edit impact: measuring full rebuilds before reuse (#660)

This is a **shadow measurement**, not an incremental compiler. Nothing is
skipped. Each state gets a new checked frontend, module graph, compiler and VM.
REPL append costs do not answer what happens when an earlier definition changes.
Neither the CLI nor the language has a new mode or a new dependency.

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
the IDs and reasons for predicted rechecking and execution impact. `cold`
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
