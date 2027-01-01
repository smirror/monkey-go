# What can a checked function do? (#659)

`effects.Analyze` takes an entry path, an accepted `typecheck.Result` and
`TypeSession.CheckedModules()` from the same check. It returns a report, not
a runnable program. The executable example in `src/effects/example_test.go`
explains why `answer()` depends on a file:

```text
answer call 3
load read_file 2
```

The last number is the source line. Each step also includes the definition's
module and the full span of the call or operation. Change only `load` to
return `42` without reading a file and check the project in a fresh session.
`answer` keeps its type but loses this path. The analyzer rebuilds its graph
on every request; it does not cache by signature or reuse REPL history.

## What a report means

- Look up `effects.ID{Module: path, Name: name}` with a presence check. As in
  [#660](https://github.com/smirror/monkey-go/issues/660), only logical project
  paths and top-level names cross checks. `$init` owns executable top-level
  statements, imports and value initializers. Local closures have separate
  call edges but share the enclosing ID. Creating a closure does not call it.
- Function declarations describe possible effects of the body. Other value
  declarations describe **evaluating the initializer**, not every future use
  of the value. A top-level import runs under `$init`, not under every function
  reading its namespace. Inspect initialization separately from calls.
- Each reported kind has one shortest witness. Edges are resolved within a
  checked unit by binding identity, and across units by checked namespace
  and export tuple. Direct causes flow back to callers until no new
  `(function, kind)` pair appears, including in mutually recursive groups.
- The graph conservatively includes deferred work, potentially forced lazy
  arguments and callback arguments that may run. It prunes literal short
  circuits, unused by-name parameters of known functions and uncalled bodies.
  It does not predict callback counts, execution order or all unreachable
  branches. A concrete callback contributes effects at its own call site;
  the open call through the parameter can still contribute `Unknown`.
- Writes to local variables are not writes to captured or global cells.
  Mutable captures can cause reads as well as writes. Arithmetic failure
  includes possible overflow and division by zero, not ordinary error values
  returned as `Result`.

## Limits

Missing summaries, missing module targets, mutable call targets and unresolved
indirect dispatch must not be treated as pure. Check `Unknown` **in addition**
to specific kinds. `std:time` parsing and formatting do not read a clock.
There is no dedicated runtime clock or randomness primitive in this version.
An opaque `std:host` callback may consult either, read or write state, or do
other work: it reports both possibilities and `Unknown`, without interpreting
the callback's string argument as a contract.

The analysis does not evaluate Monkey expressions, invoke a host callback,
open a file, change execution permissions or authorize skipping work. It
classifies dependencies, not exact resource paths or every runtime fault.
Even a function with no recorded effects may fail or never return. No calls
are removed and no tests are skipped. Run `go test -count=1 ./src/effects`
to check the example and the regression cases.
