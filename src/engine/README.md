# Engine sessions and static analysis

`monkey check --types program.mk` parses, expands macros, resolves names,
and checks types without evaluating the program. `monkey check` also rejects
unresolved [typed holes](../../docs/reference/type-checking.md#typed-holes)
but does not resolve names or infer types. `Result.Holes` exposes the typed
analysis of incomplete expressions even when `Result.Next` is nil.
Static semantic/type errors use the existing
source-located diagnostic format and failure exit code; syntax/macro errors
retain their usage exit code. No program output, input or data-file operations are performed. By default
only the entry source is read from disk. `--types --module-root DIR`
additionally grants dependency source reads without executing modules.

For a [project report](../../docs/reference/typed-modules.md#inspecting-a-project),
use `Result.Imports` for direct import sites and `CheckedModules` for the
transitive graph. Each namespace supplies its logical `ModulePath()`.
`TypeSession.ModuleExports(layout)` returns public signatures and source
locations from the same accepted tree. It does not reload any source.
Use `TypeSession.AnalyzeModule(path)` to check a library with its final
export map and private declarations. Like an ordinary import, a successful
check pins the source in that session. The [editor server](../../docs/reference/source-tools.md#editor-support)
starts a fresh session for each affected document after an edit.

Checked sessions include [standard modules](../../docs/reference/standard-library.md#embedded-monkey-modules).
Only the defining module sees its private primitives. Static analysis
receives their signatures without file grants. The VM shares capability-free
builtin objects with the interpreter. For [binary files](../../docs/reference/standard-library.md#binary-files),
it executes dedicated instructions using the current session's Files grant.
The interpreter binds the same grant inside `std:fs`. No imported module
can acquire a host grant through its type signature.
A literal import selects an embedded source without calling `ModuleSource`.
Compilation uses the same per-session snapshots as file modules. For the
lower-level VM API, pass `TypeSession.CheckedModules()` to
`compiler.Session.CompileWithModules`. See the [standard library](../../docs/reference/standard-library.md#embedded-monkey-modules)
for the exported signatures.

Go hosts can use `engine.AnalyzeTypes(filename, source)` for one source unit,
or `engine.NewTypeSession()` to analyze multiple submissions:

```go
s := engine.NewTypeSession()
first := s.Analyze("first.mk", "let mut x: i64 = 1;")
second := s.Analyze("second.mk", "x += 2; x")
// Inspect Diagnostics, Type, Analysis and Next on each result.
```

Analysis sessions have their own lexical/type state and macro environment;
they never create a runtime environment. Parsing/expansion use a tentative
copy-on-write macro name snapshot. Successful analysis commits both the
macro and lexical/type snapshots; syntax, expansion, name or type errors
discard the tentative state. Previously returned states remain unchanged.
Calls on one session must be serialized. Macro expansion retains its
existing cross-submission name-shadowing rules.

This analysis API is also the basis for opt-in typed execution.
Ordinary run, REPL and engine.Session.Execute retain dynamic semantics
unless typed mode is selected. See [typed execution](../../docs/reference/typed-execution.md)
for user-visible checked execution and session behavior.

`NewTypeSessionWithModules(ModuleOptions{Source: source, Entry: entry})`
checks static module dependencies without a runtime environment. Both
analysis and execution stage their module graph until a successful check.
The graph owns checked source snapshots and closed namespace layouts;
execution initializes those exact lowered programs on demand and caches
successful values in the existing rooted loader. A rejected check never
installs its tentative dependency graph. The type checker receives only
an import-signature resolver, not a filesystem or runtime capability.
See [typed modules](../../docs/reference/typed-modules.md).

See [type checking](../../docs/reference/type-checking.md) for inference and representation rules.

Public type exports use a synthetic final tuple with analysis-only entries
for bare type identifiers. The checker records their declaration identities;
lowering erases those entries and the namespace layout stores their
immutable static descriptors separately from runtime fields. Qualified
annotations resolve the namespace binding in the shared semantic IR.
No type names become runtime objects. Public type descriptors are preserved
in the pinned checked module snapshot, including generic nominal identity.

Public module methods and conformance witnesses retain nominal receiver and
contract identity instead of transferring source-unit-local binding IDs.
The root checker activates signatures at direct immutable imports; runtime
reconciliation keeps only successfully initialized namespace identities.
The interpreter shares a nominal registry across isolated checked module
environments, with nested initialization transactions for registration.
No user code runs while building module signatures.

See [performance measurement](../conformance/PERFORMANCE.md) for the
correctness-checked phase and session benchmarks. Production execution has
no timing hooks or benchmarking dependencies.

For opt-in build-time generation from checked module exports, see
[checked source generation](../derive/README.md).
