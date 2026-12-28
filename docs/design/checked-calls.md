# Normalizing checked calls (#603)

## Boundary and choice

The expanded AST already identifies each occurrence, including occurrences
with identical macro spans. `semantic.Resolve` assigns binding IDs, access
classes, captures and provisional argument frames. It cannot decide from
`x.get(...)` whether `get` is a field, method or intrinsic. The checker
selects the receiver operation, instantiates signatures, and may rerun
resolution to fix eager/by-name frames or to check generated bound-method
closures. Only **after** those passes succeed does `Result.normalizeCalls`
finish the entries in `Analysis.Calls`. A rejected result has no executable
call kind. Normalization neither evaluates code nor installs a session state.

An independent high-level IR could make every operand and control edge
explicit, but would need a correspondence to expanded nodes for diagnostics,
coercions, generic templates, verifier terms and retained REPL closures. A
second resolver would also risk assigning different IDs. Instead, extend the
existing node-indexed IR: one pass over resolved calls, no cloned expression
tree. Consumers share the operation, not a helper that repeats the syntax
classification in each backend. The trade-off is a larger call table even
in provisional resolution, and consumers still need the original tree.

## Operation and consumers

The key supplies the source span and ordered argument expressions. The
entry keeps their modes and frame IDs, checked result, full signature when
recorded (including method receivers), dispatch kind, normalized callee and
local binding ID where one exists. `Origin` links enclosing macro expansions
innermost first. This is lexical provenance, **not** an extra runtime stack:
a closure may be invoked after its defining expansion returns. The existing
expansion nodes and bytecode macro regions still control runtime traces.
Imported method identities and interface contracts stay in the corresponding
unit's side tables; a foreign binding ID is not a local slot.

- `id(42)` and `id<i64>(42)` select the same binding and signature for
  `fn id<T>(x:T)->T{x}`. Likewise `p.id(42)` and `p.id<i64>(42)` select
  the same generic method. Only checked type applications are transparent;
  the tensor constructors record that decision via their target descriptors.
  In `source()[0](arg())` the **whole** subscript is the callee. Evaluating
  only `source` would drop both the call and the selection.
- `typecheck.LowerInterpreter` copies the normalized callee, signature and
  method dispatch into the executable AST. `evaluator` still runs that AST,
  including forcing a lazy field's arguments at each use. It also serves the
  unchecked interpreter, which has no checked operations. Runtime object
  checks, intrinsic execution and dynamic witness lookup remain there.
- `compiler` no longer peels every indexed method target or retests method
  tables for intrinsic eligibility. It uses the selected kind, binding and
  intrinsic operation, substitutes templates and emits the applicable VM
  instruction. The original typed application site remains available for
  specialization. Backend support and arity checks still apply.
- `verify` no longer unwraps type applications independently for member and
  named calls. It uses the same target and binding, but still checks proof-unit
  availability, concrete signatures, witnesses and supported receiver types.
  An indexed callable is not thereby a direct top-level function. No new
  verification rule or execution fallback is introduced.

Do not flatten receiver and arguments into an eager list. For a method,
`source().get(mark(2))` evaluates the receiver once, then the argument.
For a stored `fn(lazy i64,i64)->i64`, the second argument runs before the
first is forced, and the first can be forced twice. Similarly `v?.id(arg())`
can exit before `arg()` and `false && ...` must skip its right operand.
`?`, patterns and short circuit remain explicit in their existing nodes.
`src/conformance/call_operations_test.go` checks traces, propagation,
source/stack positions and partial submission commits in both checked engines.

## Measurement

Baseline `664cfcb` versus this change, Apple M4 Pro, macOS 27.3.1, Go
1.27.5 darwin/arm64. Use the same
[`BenchmarkCallAnalysis`](../../src/typecheck/call_operations_benchmark_test.go)
file in each tree (copy just that file into the baseline). Parse once per
case, time fresh resolution and checking, not parsing, lowering or execution.
Build once per tree with distinct output paths. Run seven pairs, alternating
which binary starts first; medians, with time ranges in brackets.

```sh
export GOMAXPROCS=3 GOGC=100 GOMEMLIMIT=off
go test -buildvcs=false -c -o "$bench" ./src/typecheck
go build -buildvcs=false -o "$cli" .
"$bench" -test.run='^$' -test.bench='^BenchmarkCallAnalysis$' \
  -test.benchmem -test.benchtime=200ms -test.cpu=3
```

| Input | Baseline µs/op | Changed µs/op | B/op before → after | allocs/op before → after |
|---|---:|---:|---:|---:|
| no calls | 3.29 [3.11, 3.44] | 3.20 [3.07, 3.51] | 9,112 → 9,112 | 128 → 128 |
| 64 method calls, half explicit | 638.11 [620.65, 675.40] | 652.46 [607.64, 699.24] | 1,225,616 → 1,260,210 | 15,568 → 15,568 |
| lazy field colliding with method | 64.16 [60.88, 75.46] | 62.36 [61.43, 74.19] | 125,022 → 126,237 | 1,539 → 1,539 |

For CLI startup, use a fresh process each time, **warm** filesystem caches,
and this one-line `calls.mk`:

```monkey
struct P{x:i64};method P.id<T>(self,x:T)->T{x};let p=P{x:0};print(p.id<i64>(42))
```

Time Python `subprocess.check_output([cli, *args, "calls.mk"])` with
`time.perf_counter_ns()` through exit. Check success and empty stdout for
`check`, `42\n` for `run`. Alternate order for 36 pairs per command, discard
the first five pairs, report median [min, max] milliseconds. This includes
process launch, input, checking and any execution, not just initialization.

| CLI arguments | Baseline ms | Changed ms |
|---|---:|---:|
| `check --types` | 4.732 [3.783, 6.628] | 4.822 [3.625, 7.577] |
| `run --types` | 4.776 [3.851, 7.102] | 4.774 [3.931, 6.403] |
| `run --engine=vm` | 4.208 [3.683, 5.147] | 4.162 [3.617, 4.913] |

Parallel workloads shared the host. All timing ranges overlap; these samples
establish neither a speedup nor timing equivalence. Median analysis time
rose for 64 methods and fell for the lazy field. Both call workloads allocated
more bytes (+34,594 and +1,215 respectively) despite unchanged median
allocation counts. These are allocation volumes, not retained memory; the
inputs do not measure macro-heavy code or long-lived sessions.

## Migration decision

Do not replace the entire tree on this evidence. First profile larger
modules, macro-heavy inputs and retained sessions; compare compact or sparse
call metadata if table growth matters. Next consider one duplicated operation
at a time: for propagation specify the success payload and exact early-exit
boundary; for patterns specify binding IDs, guard order and failure edges.
Require a second consumer, negative order/unsupported tests and new cost
measurements for each. Revisit an independent IR only if shared control-flow
needs justify maintaining a separate origin map. No SSA or LLVM migration
is needed for this step.
