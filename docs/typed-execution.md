# Opt-in typed execution (#259)

`monkey check --types file.mk`, `monkey run --types file.mk`, and
`monkey repl --types` use the same static checker. The Go host sets
`engine.Options.Typed`. Dynamic execution remains the compatibility
default. There is no fallback to dynamic execution after a type error.

Parse and macro expansion run on a tentative macro snapshot; the checker
resolves names and types before any user expression executes. Successful
analysis is lowered to a separate interpreter AST, erasing type annotations
materializing exact numeric literal fitting, and retaining source spans and
declaration IDs. The original
checked AST and type/operator/call side tables remain available for
Compiler consumers. Values and closures use the existing interpreter
representation. This is erasure, not a new VM or monomorphizing compiler.

After execution (success, return, or runtime diagnostic), the persistent
typed state is reconciled against actual visible root cells by declaration
ID, not by inspecting dynamic value tags or replaying source. This preserves
mutations, installed declarations, shadows, existing captured cells, and
already registered macros. Unexecuted declarations are not exposed.
A failed static check commits neither macros nor runtime effects. Runtime
failures do not roll back external output or file writes. If the backend
ever reports an unknown executed ID, the typed session fails closed rather
than inventing a type or resetting its runtime environment.

Typed imports remain unsupported; they are diagnosed before module loading.
Explicit generic declarations and calls are checked and erased for
interpreter execution.
Tagged Option/Result pattern matching also uses the checked interpreter.
Annotation-directed higher-rank callable types are also supported.
General operator constraints and VM lowering remain separate work. Decisions 4/5 are provisional and are not needed for this
opt-in execution boundary. The staged opt-in mode does not guarantee that
all dynamic programs are accepted or that all runtime errors are prevented.

A checked const initializer is folded before runtime effects start. The
literal is installed as an immutable value only if execution reaches the
declaration; persistent REPL name visibility follows the same executed-binding
reconciliation as let. A failed constant check commits nothing.
