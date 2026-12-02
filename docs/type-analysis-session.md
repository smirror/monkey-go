# Opt-in static analysis and session state (#259)

`monkey check --types program.mk` parses, expands macros, resolves names,
and checks types without evaluating the program. Existing `monkey check`
remains syntax/macro-only. Static semantic/type errors use the existing
source-located diagnostic format and failure exit code; syntax/macro errors
retain their usage exit code. No program output, input, file operations,
or module loading is performed. Only the source file is read.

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

These changes establish a reusable checking boundary, not typed execution.
`run`, interactive REPL and ordinary `engine.Session.Execute` retain their
current dynamic semantics. Choosing the future default execution mode,
reconciling runtime errors and partially executed submissions, and typed
module imports are separate steps. Compiler clients can consume the same
analysis result; checked generic/candidate-frame lowering remains open.

See [type checking](type-checking.md) for inference and representation rules.
