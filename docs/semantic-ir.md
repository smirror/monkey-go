# Shared semantic IR (#254)

This phase adds an independent analysis pass; the dynamic interpreter and CLI
retain their current behavior. Pass a successfully parsed, macro-expanded
program to `semantic.Resolve`. This package never calls the interpreter,
a host builtin, module source or I/O. Both the future checker and Compiler
will consume the same analysis, rather than resolve names separately.

```go
state := semantic.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
analysis := semantic.Resolve(expandedProgram, state)
if len(analysis.Diagnostics) == 0 {
    // The caller may commit analysis.Next when the submission is accepted.
}
```

## Bindings and frames
A declaration creates a fresh BindingID, even for same-name shadowing.
Every occurrence in the expanded AST maps to its resolved declaration,
access class, and read/write use. Binding records contain lexical symbol
(including syntax context), source span, kind, frame, scope, slot, mutability,
lazy parameter and recursive initialization metadata. Builtins use a
separate registry, not mutable cells. Module imports are distinguished
when the original builtin is statically recognizable; dynamic export types
and static import signatures remain #271. Hosts may explicitly supply
external globals/modules. Type side tables are initially empty; #255
and subsequent checkers populate them using the #252 type model.

Frames distinguish root, functions, by-name argument thunks and candidates
whose evaluation mode is not yet known. Slots are numbered per frame,
not reused across declarations. Each loop iteration creates fresh cells
for its iteration scope; scope IDs identify lifetime, not a single
runtime allocation. Captures are forwarded transitively through nested
frames. Mutable, recursive and by-name bindings require cells; other
captures can use values. Direct function-literal declarations prebind
their own cell before resolving the body, supporting recursion and
shadowing as the interpreter does. General forward references remain
unsupported.

Macro-private symbols retain origin; argument binders delegate to the
caller as in the interpreter. Free hygienic names use the root fallback,
not unrelated caller locals. The executable macro expansion body is
analyzed, not its diagnostic call metadata. Loop control has its own
resolved LoopID; labels match the parser's immutable hygienic identities.
Functions and lazy/candidate frames reset loop control scope.

## Conservative flow and callable modes
An if block shares its surrounding runtime scope. The resolver analyzes
both branches independently. Literal Boolean conditions can select the
binding namespace of the chosen path, while both branches are checked.
For nonliteral conditions, differing or absent branch bindings are marked
path-dependent; subsequent use requires a definite declaration (or a
future flow-sensitive resolution rule). Logical short circuit has the
same join rule. This deliberately rejects some dynamically valid code.
No arbitrary choice of a branch, implicit Any, or runtime name search
stands in for a unique lexical binding. Repeated while-condition and
unordered HashMap-pair declarations that escape the expression are
diagnosed; per-iteration/local declarations are supported. HashMap pairs
are analyzed in source-span order (synthetic equal spans are not a
portable ordering). This does not change their runtime evaluation order.

Direct functions, known immutable aliases and builtins have known
argument modes. For mutable or higher-order callable values, modes are
explicitly unresolved; the resolver produces candidate thunk frames.
A later type checker must finalize modes and eager lowering before VM
compilation. Declarations escaping a candidate argument, return and
cross-boundary loop control require a definite mode; the initial pass
rejects these ambiguous cases. By-name arguments are analyzed even if
not forced, so an unused missing identifier is not statically accepted.
These are conservative checker boundaries, not changes to dynamic execution.

## Session state and diagnostics
State snapshots keep definite/ambiguous root names, builtin identities,
global slot counters and earlier globals referenced by existing closures.
A successful analysis produces Next; a failing analysis does not mutate the
input state or offer a commit. Root IDs persist across accepted submissions;
each new binding, frame, scope and loop receives a new identity. The maps
in Analysis are tied to that expanded AST and not a wire serialization.
The caller must serialize use of a session. Runtime environments can snapshot
visible root declaration IDs using ExecutedRootBindings. Semantic and typed
states expose WithExecutedBindings to reconcile a checked tentative state
against those installed identities without mutating the prior snapshot.
Actual interpreter integration is separate under #259. Diagnostics are
source-located.

The resolver does not perform type inference, evaluate truthiness of
general expressions, infer arbitrary call modes, or provide a complete
CFG/definite-return analysis. The semantic boundary tests are deliberately
separate from dynamic conformance fixtures. Type checking, flow refinement,
and integration are #255–#259; bytecode lowering is #213–#216.
