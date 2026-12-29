# Typed execution

The interpreter is the default engine. Both checked engines resolve names
and types before running any expression. Neither retries failed checks or
unsupported operations in unchecked mode.

| Command | What runs |
| --- | --- |
| [`fmt`](source-tools.md#formatting) | Parse and format without expanding macros or running the program |
| [`test`](source-tools.md#running-tests) | Run each test in a fresh checked interpreter or, with `--engine=vm`, a checked VM |
| `check` | Parse, expand macros and reject unresolved holes without running the program |
| `check --types` | Also resolve names, types and granted literal module dependencies; report [typed hole](type-checking.md#typed-holes) contexts |
| [`check --modules`](typed-modules.md#inspecting-a-project) | Type check and report the reachable modules, source hashes and exports |
| `run`, `repl`, no subcommand | Unchecked interpreter, with the REPL when no subcommand is given |
| `run --types`, `repl --types` | Checked interpreter |
| `run --engine=vm`, `repl --engine=vm` | Experimental checked bytecode VM |

[Deferred cleanup](language-spec.md#deferred-cleanup) runs in both interpreter
modes and in the VM. In checked code, a cleanup must type-check as Unit
before execution. The unchecked interpreter checks the result when it runs
the cleanup; it does not enable typed-only features. A failed cleanup can
therefore occur after other effects. The verifier and native backends do
not model deferred cleanup; they must not silently omit it.

## Default change

Static checking will become the default in the first separately announced
breaking release whose candidate passes the migration tests below and whose
release notes identify the unchecked compatibility path for scripts and Go
hosts. No version or date has been assigned. The current release keeps
unchecked interpreter execution available throughout migration. Scripts
can select it explicitly with `--engine=interp --types=false`. The VM always
checks, even with `--types=false`. Changing the type-checking default does
not select the VM.

## Migrating a program

Check the mode first. An unchecked interpreter can fail when it reaches a
construct; the checked interpreter and VM reject invalid programs before
running them. A successful syntax-only `check` is not a migration test.

| Example | Default `run` | `run --types` and `run --engine=vm` |
| --- | --- | --- |
| `let n:i64=42; n` | Annotation requires checking | `42` |
| `struct P{x:i64}; P{x:42}.x` | Type declaration requires checking | `42` |
| `enum E{A}; match E.A{E.A=>42}` | Type declaration requires checking | `42` |
| `const n=42; n` | Constant requires checking | `42` |
| `fn f()->Option<i64>{some(some(42)?)}; f()` | Annotation rejected first; `?` itself also requires checking | `Some(42)`; use a known Option or Result return type |
| `import std.math as m; m.sqrt(9.0)` | Embedded modules require checking | `Ok(3.0)` |
| `import lib as m; m.n` with an exported `n=42` | Namespace is a HashMap; use `m["n"]` | `42`; string indexing rejected, use `.n` |

The file example requires a module root, not a data-file grant. Run
`go test ./src/conformance -run 'ExecutionModeMigration|UncheckedMigration'`
for the cases above, including the old indexing form and the isolated `?`
diagnostic. The [default change](#default-change) is a separate release decision.

First check a file without executing it. Then compare both engines using
the same arguments, input and independent copies of any writable data.

```sh
./monkey check --types program.mk
./monkey run --types program.mk
./monkey run --engine=vm program.mk
```

```monkey
let xs: Array<i64> = [1, 2, 3];
fn double(x) { x * 2 }
print(double(xs.get(0).unwrapOr(0))); // 2
```

Both file engines print only explicit output. A syntax or macro error exits
with status 2. Static, compilation, runtime and I/O errors exit with status
1. A program returning an ordinary `Err` value can still exit successfully.
The VM reports a compilation diagnostic for unsupported code or exceeded
bytecode limits before running the submission.

| Migration signal | How to preserve the intended behavior |
| --- | --- |
| Empty array or map with no element context | Supply a type, for example `let xs: [i64] = []` or `let h: {String: i64} = {}`. |
| An operation or call receives a value that may be `None` | Match the missing case, or use `xs.get(i).unwrapOr(0)` if zero is an appropriate fallback. The fallback expression runs eagerly. |
| A binding changes type | Declare the intended alternatives, as in `let mut x: i64 \| String = 1`, and narrow them with `match` before type-specific operations. |
| A condition uses truthiness | State a Boolean test such as `xs.len() > 0` or `result.isOk()`. |
| An identifier is missing in a skipped branch or callback | Define or remove the reference. Checking covers unevaluated syntax. Runtime short-circuiting still skips its effects. |
| A match arm is unreachable | Remove it, or declare the intended wider input, for example `let r: Result<i64,String> = err("bad")`. |
| An overload or receiver is ambiguous | Supply an argument type, a callable signature or a determining use in the same submission. |
| Module lookup by string | Grant a module root, publish names with `export fn` / `export const` (or a final literal export map), and use `lib.add(2)`. A missing export is a static error. |
| Annotations or named types fail in unchecked mode | Select checked execution. `type Name Base` creates a distinct type. |

Use tuples to keep heterogeneous fields at known positions. This stable
sort preserves the order of records with the same key.

```monkey
let rows = [(1, "a"), (0, "b"), (1, "c")];
rows.sort(fn(a, b) { a[0] < b[0] }) // [(0, b), (1, a), (1, c)]
```

See [type checking](type-checking.md) for inference limits and
[typed modules](typed-modules.md) for the export contract.

## REPL and host capabilities

```sh
./monkey repl --types
./monkey repl --engine=vm
```

Each REPL displays the final value and keeps successful bindings across
submissions. Submit a function and its determining use together if the
definition alone is ambiguous. A rejected check or compilation installs no
definitions or macros. A runtime error retains completed effects, including
writes to existing bindings. A declaration that execution did not reach
does not install a value. Type declarations and macros follow their
separate declaration rules.

Both engines support input, prompts and [one-shot streams](../design/stream-boundary.md).
The REPL shares one line reader with the program. File execution also
exposes arguments after the source path through `args()`.

- `--module-root DIR` permits module source reads during checked analysis,
  file execution and the REPL. Checking never runs module initializers.
- For `run`, `--fs-root DIR` permits data reads and `--fs-write` also
  permits writes. A module grant alone gives no data access. The CLI REPL
  has no data-file grant flags.
- Both engines deny external file and module access by default.
  [Embedded modules](standard-library.md#embedded-monkey-modules) need no grant. See the
  [standard library](standard-library.md) for recoverable I/O failures.

## Embedding in Go

```go
// Import fmt, monkey-go/src/engine, monkey-go/src/vm and monkey-go/src/vmrepl.
const source = "fn inc(n){n+1}; inc(41)"
analysis := engine.NewTypeSession()
checked := analysis.Analyze("sample.mk", source)
if len(checked.Diagnostics) > 0 {
    fmt.Println(checked.Diagnostics)
    return
}

interp := engine.NewSession(engine.Options{Typed: true})
machine := vmrepl.NewSession(vm.Options{})
a := interp.Execute("sample.mk", source)
b := machine.Execute("sample.mk", source)
if len(a.Diagnostics) + len(b.Diagnostics) > 0 {
    fmt.Println(a.Diagnostics, b.Diagnostics)
    return
}
fmt.Println(a.Value.Inspect(), b.Value.Inspect()) // 42 42
```

`engine.NewSession(engine.Options{})` retains the unchecked contract.
`Analyze` commits analysis state only. `Execute` checks its own source in
the selected execution session. Reuse a session for successive submissions
and serialize calls to it. An empty input can have a nil value.

Pass `Stdout`, `Stdin`, `Args` and `Files` explicitly in each engine's
options. A host owns its file root and grants read and write independently.
For external modules, pass `engine.ModuleOptions` through `engine.Options.Modules`,
`engine.NewTypeSessionWithModules` or `vmrepl.NewSessionWithModules`.

To grant [integer callbacks](standard-library.md#host-callbacks) to a
checked session, set `CallI64` on `engine.Options` or `vm.Options`.
Only expose names that every imported module may call. Keep the dispatcher
alive for the session and avoid reentering the same session. The host
implements its own arithmetic and error checks.

```go
// Import math in addition to the packages above.
next := func(name string, n int64) (int64, bool) {
    if name != "next" || n == math.MaxInt64 {
        return 0, false
    }
    return n + 1, true
}
session := vmrepl.NewSession(vm.Options{CallI64: next})
result := session.Execute("host.mk", `import std.host as host; host.callI64("next",41)`)
if len(result.Diagnostics) == 0 {
    fmt.Println(result.Value.Inspect()) // Ok(42)
}
```

## Migration tests

Run `go test ./src/conformance ./src/cli ./src/engine ./src/vmrepl` from
the repository root. The suite replays existing programs in independent
sessions, compares both checked engines including effects and complete
diagnostic spans, and records deliberate differences from unchecked
execution in `src/conformance/testdata/checked.json`. The migrated examples
must reproduce the original expected output and values. Static errors
cannot stand in for a VM compilation failure.
