# Rebuilding an edited project in one process (#666)

[The baseline](./edit-impact.md) identified checking as the largest phase
and favored module granularity. `vmedit.EditSession` now **skips actual work**.
It is an opt-in Go API, not a change to the CLI or the REPL. Pass a complete
in-memory project on each call, serialize calls and use one session per project:

```go
var session vmedit.EditSession
req := vmedit.EditRequest{Entry: "main.mk", Files: map[string]string{
    "main.mk": `import lib as l; l.f(5)`,
    "lib.mk":  `fn f(x:i64)->i64 { x+1 }; {"f":f}`,
}}
first := session.Run(req) // first.Value == "6"
req.Files["lib.mk"] = `fn f(x:i64)->i64 { x+2 }; {"f":f}`
next := session.Run(req) // next.Value == "7"; inspect next.Stats and Diagnostics
```

The input map must not change during a call. No filesystem or output grants
are added. A new VM runs even on a complete hit. The API returns display type,
printed value and located diagnostics, not executable objects. Discard the
session to release the last successful revision. Failed checks, compilations
and executions never replace it.

## Two different validity tests

1. `engine.EditChecker` matches the logical entry and paths, exact source
   strings, compiler schema and bytecode versions, embedded library checksum,
   VM target (OS/architecture) and caller configuration. Compiler and library
   code are fixed for the lifetime of this binary. The dependency summary is an
   ordered list of actual import requests and their resolved namespace objects.
   Replaying it in a fresh graph checks current paths, import depth and cycles;
   removed modules do not remain visible. A failed probe is checked normally
   to report current spans and import frames. This can cost more than a miss.
2. A changed file, including a comment edit, is analyzed again. For a direct
   scalar function interface with identical ordered exports and exact types,
   the **new** plan can keep the previous namespace identity. Importers can
   reuse their checks without reusing the old implementation. Layout changes
   propagate to consumers. Non-scalar or opaque modules permit whole-input
   matches only; after detecting a source change in such a project the checker
   starts cold. Macro-containing inputs are conservatively excluded from
   retention, even on a textual match. The checker never guesses from IDs or
   diagnostic coordinates alone.
3. `compiler.EditCache` independently matches both the namespace **and** the
   immutable checked snapshot of each module, in dependency-first order. Code
   contains absolute addresses, so only a contiguous initializer prefix and
   its corresponding slots, tables and queued declarations are restored. Stop
   at the first mismatch or unsupported specialization; don't carry a prefix
   across entry constraint witnesses. Entry code and queued function bodies
   are lowered again on partial hits. Only an identical project can reuse the
   complete validated image. No previous runtime variables, module instances,
   stacks or closures are cached.

These are private in-process artifacts, not a disk or untrusted input format.
In addition to version, shape and manifest checks, `internal/editguard` now
fingerprints the entire bytecode image, including constants (exact float bits),
spans, nested plans, templates, captures and address tables. Prefixes also
check slot maps, table boundaries and the lowering queue before restoring.
This detects accidental changes that still pass structural validation, such
as `40` becoming `99` in the initializer of an unchanged module. Both full
and prefix regression tests require a miss, equality with a fresh VM result,
and a subsequent healthy hit. Shared compiler-owned AST, type and source
objects are referenced by identity and must stay immutable. These checks are
not authentication. Unknowns and invalid keys are misses, not permission to
run stale code. `Stats.Misses` and `Stats.Fallback`
explain check misses and cold starts.

A valid artifact can still belong to the wrong revision. The checker binds
source text, resolved imports, entry result, module results and reuse policy
in one manifest. A missing or swapped entry triggers a full check on both
ordinary and exact-only paths. Independently, the VM checks that the image
belongs to that root **and every checked module**. A leaf edit can preserve
the root and namespace identities but still require different code.
`TestEditIdentity` and `TestEditCachePairing` exercise these associations.

## Reproduce

From the repository root, Go 1.27.5, macOS 27.3.1 arm64, Apple M4 Pro, 64 GiB.
Measured commit `2ca449f7e907367ccf7f5ea9b19e958659e3c39e`. Use an empty
scratch directory for `bin` (the subshell removes only its own new file):

```sh
go test -count=1 ./src/engine ./src/compiler ./src/vmedit
(
  set -eu
  temp=$(mktemp -d)
  bin="$temp/edit.test"
  trap 'rm -f "$bin"; rmdir "$temp"' EXIT
  GOMAXPROCS=2 go test -p 2 -c -o "$bin" ./src/vmedit
  export GOMAXPROCS=1 MONKEY_REUSE_SAMPLES=51
  "$bin" -test.run='^TestEditPerformance$' -test.v
  for mode in full incremental; do
    MONKEY_REUSE_RSS=$mode MONKEY_REUSE_FIRST=1 /usr/bin/time -l "$bin" -test.run='^TestEditPerformance$'
    MONKEY_REUSE_RSS=$mode /usr/bin/time -l "$bin" -test.run='^TestEditPerformance$'
    MONKEY_REUSE_STORAGE=$mode "$bin" -test.run='^TestEditStorage$' -test.v
  done
  "$bin" -test.run='^TestEditOneShot$' -test.v
  "$bin" -test.run='^$' -test.v
)
```

`EDITPERF` JSON rows carry iteration, mode, step, elapsed ns, work and stored
bytes. Repeat each memory command in five fresh processes, alternating mode
order. On Linux use `/usr/bin/time -v` and check RSS units. For the last two
commands compare process wall times over 21 alternating pairs (here Python
3.15.3 `time.perf_counter_ns()` around `subprocess.run`, output captured).
The no-test invocation measures harness overhead, not an application result.

## Measurements

Each iteration starts a new session, not a new process. After an untimed
warm-up, alternate mode order. The full path uses a new type session, compiler
and VM **at every step**, without cache construction. Time includes building
and running, not fixture creation, parity checks or printing. Measure reference
counts separately with the observed loader. Compare #658-style typed values
or located faults, extended to include the complete diagnostics, source spans
and stacks. Both paths must also match pinned observations in `TestEditReference`
and `TestEditReplay`. No unsupported route or timeout is counted as a match.

51 iterations × 15 steps × 2 modes = 1,530 observations. Both time columns are
**p50 / p95 in µs**, nearest rank. Counts were stable across repetitions.

- Full: attempts **each** to load, parse and check. Incremental: loads / new
  parses and checks (equal counts here) / reused checks. Unlike #660's distinct
  files, these counts include repeated attempts on rejected imports.
- Regions: new / reused module initializers plus entry. Bodies: new / reused
  queued functions. Full builds regenerate the sum of each pair with no hits.
  A dash means compilation and execution were not reached.
- Bytes: retained source / encoded code (complete image plus prefix copy).
  Full rebuilds retain neither. This is payload, **not** an AST size estimate.

| Step | Full µs | Incremental µs | Full | Incremental | Regions | Bodies | Bytes |
|---|---:|---:|---:|---:|---:|---:|---:|
| initial | 384.7 / 561.9 | 372.7 / 698.3 | 5 | 5 / 5 / 0 | 5 / 0 | 8 / 0 | 469 / 870 |
| none | 374.0 / 708.5 | 13.7 / 23.4 | 5 | 5 / 0 / 5 | 0 / 5 | 0 / 8 | 469 / 870 |
| comment | 309.5 / 554.4 | 80.5 / 219.0 | 5 | 5 / 1 / 4 | 1 / 4 | 8 / 0 | 489 / 870 |
| undo-comment | 325.6 / 672.9 | 72.9 / 204.0 | 5 | 5 / 1 / 4 | 1 / 4 | 8 / 0 | 469 / 870 |
| leaf | 354.9 / 622.9 | 71.9 / 177.7 | 5 | 5 / 1 / 4 | 4 / 1 | 8 / 0 | 469 / 870 |
| undo-leaf | 347.0 / 609.5 | 65.6 / 175.1 | 5 | 5 / 1 / 4 | 4 / 1 | 8 / 0 | 469 / 870 |
| shared | 327.5 / 595.8 | 83.6 / 243.5 | 5 | 5 / 1 / 4 | 5 / 0 | 8 / 0 | 469 / 870 |
| undo-shared | 314.2 / 593.3 | 100.5 / 243.6 | 5 | 5 / 1 / 4 | 5 / 0 | 8 / 0 | 469 / 870 |
| public | 315.7 / 532.2 | 319.8 / 625.8 | 6 | 7 / 6 / 1 | — | — | 469 / 870 |
| shifted | 409.5 / 586.6 | 314.5 / 629.5 | 6 | 7 / 6 / 1 | — | — | 469 / 870 |
| fixed | 390.1 / 605.0 | 19.0 / 29.5 | 5 | 5 / 0 / 5 | 0 / 5 | 0 / 8 | 469 / 870 |
| add | 379.1 / 636.4 | 129.1 / 287.8 | 5 | 5 / 1 / 4 | 4 / 1 | 10 / 0 | 541 / 1010 |
| change | 390.2 / 635.4 | 99.1 / 251.0 | 5 | 5 / 1 / 4 | 4 / 1 | 10 / 0 | 541 / 1010 |
| delete | 413.2 / 643.4 | 451.5 / 729.0 | 9 | 13 / 12 / 1 | — | — | 541 / 1010 |
| restore | 388.5 / 592.0 | 132.1 / 212.8 | 5 | 5 / 1 / 4 | 4 / 1 | 8 / 0 | 469 / 870 |

The diamond returns `i64:32`; leaf and shared edits yield `42` and `34`.
Changing the public parameter rejects the call at `right.mk:2:40`, then a
comment moves it to `3:40`. Fixing restores `32`. Adding and changing a helper
yield `33` and `34`; deleting it leaves an unresolved `adjust` at `leaf.mk:1:24`.
Restoration yields `32`. Both body edits save four checks, but the shared
module comes first in code order, so it saves **no initializer generation**.
Deletion is slower here; retries cost more than the one saved check. Initial
p95 also regresses. This is not a general speedup claim.

### Memory and persistence decision

Peak RSS in MiB, median / largest of five process high-water marks (includes
test runtime, warmed filesystem, no other mode in that process):

| Workload | Full | Incremental |
|---|---:|---:|
| 51 independent first builds | 14.44 / 14.61 | 14.27 / 14.45 |
| 51 complete sequences | 16.58 / 16.97 | 16.25 / 16.31 |

RSS ranges overlap. Separately, after a warm-up and GC, measure `HeapAlloc`
above baseline across 32 live sessions sharing the input maps. Median retained
bytes per session were 216,918 initially, 218,522 after the leaf edit, 240,203
after adding declarations and 219,362 on restoration. Full mode keeps no cache;
the corresponding small deltas (37, 96, 128, 138 B) illustrate measurement noise.

**Keep this in-process.** Fresh-process p50/p95 were 4.92/5.39 ms including
one build versus 4.36/4.70 ms without a test. The measured build itself took
0.57/0.63 ms, including prelude setup, validation and execution that a disk hit
cannot all avoid. The warm-session wins do not establish a fresh-process win:
restoring the checked graph would have to reconstruct process-local identities,
validate sources and rebuild the compiler tables within that small budget.
There is no portable snapshot format here. No persisted-cache comparison was
warranted for this workload; reconsider if larger projects show a substantial
repeatable cold-build cost relative to process startup. These are test-process
measurements, not CLI startup numbers.

### Repeat after simplifying cache guards

Repeating the same protocol at `a813f3e3132a8b5bc579e6b83cd834262fafbb51`
matched all 1,530 work counts and payloads, with the same parity checks. Full
vs incremental medians (µs) were 392.2 vs 91.5 for leaf, 392.8 vs 108.5 for
shared, and 499.2 vs 599.9 for deletion. Initial p95 changed direction (1,216.3
vs 809.9 µs). Sequence RSS medians were 16.19 vs 16.00 MiB, but maxima were
16.78 vs **28.17 MiB**. No outliers were excluded. Neither cold latency nor
peak memory is a demonstrated improvement.

### Repeat with complete image and prefix integrity checks

At `50d354ed3794e526521e4fb66239265ed1618fcb` the same 51-iteration protocol
matched all 1,530 original work counts and payload sizes. The table below
includes the new integrity checks. Times are p50 / p95 in µs; use the first
table for the unchanged per-step work and byte counts.

| Step | Full µs | Incremental µs |
|---|---:|---:|
| initial | 360.0 / 577.3 | 367.5 / 678.8 |
| none | 366.2 / 614.3 | 19.6 / 31.5 |
| comment | 310.2 / 544.7 | 93.0 / 210.8 |
| undo-comment | 314.3 / 579.7 | 80.1 / 203.6 |
| leaf | 285.2 / 588.0 | 85.2 / 198.1 |
| undo-leaf | 329.5 / 571.0 | 79.5 / 168.4 |
| shared | 340.3 / 587.5 | 104.5 / 207.8 |
| undo-shared | 364.0 / 561.8 | 116.2 / 261.0 |
| public | 305.0 / 567.1 | 294.8 / 606.0 |
| shifted | 298.3 / 530.6 | 351.0 / 576.3 |
| fixed | 354.3 / 556.0 | 27.3 / 44.2 |
| add | 405.8 / 624.0 | 160.2 / 269.5 |
| change | 347.4 / 718.2 | 126.5 / 234.0 |
| delete | 404.1 / 610.0 | 468.8 / 730.3 |
| restore | 394.0 / 585.9 | 145.1 / 211.8 |

Median / maximum peak RSS (MiB) was 14.53 / 14.81 full vs 14.55 / 14.66
incremental for first builds, 16.31 / 16.58 vs 16.03 / 16.27 for sequences.
Live bytes per incremental session were 216,832 initially and 240,139 after
addition, versus 38 and 127 B of baseline noise. The one-shot build took
0.56 ms within a 5.31 ms median process time. The persistence decision stands.
