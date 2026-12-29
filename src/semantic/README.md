# Shared semantic IR

Semantic resolution is an independent analysis pass. Pass a successfully parsed, macro-expanded
program to `semantic.Resolve`. This package never calls the interpreter,
a host builtin, module source or I/O. The checker and compiler consume resolved binding information rather than resolve names separately.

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
when the original builtin is statically recognizable. The resolver still
performs no source reads: the subsequent checker accepts an explicitly
supplied import-signature resolver for literal dependency paths. Hosts may explicitly supply
external globals/modules. The type checker populates type information after resolution.

Frames distinguish root, functions, by-name argument thunks and candidates
whose evaluation mode is not yet known. Slots are numbered per frame,
not reused across declarations. Each loop iteration creates fresh cells
for its iteration scope; scope IDs identify lifetime, not a single
runtime allocation. Captures are forwarded transitively through nested
frames. Mutable, recursive and by-name bindings require cells; other
captures can use values. Direct function-literal declarations prebind
their own cell before resolving the body, supporting recursion and
shadowing as the interpreter does. Consecutive ordinary immutable function
bindings may capture missing names from the same run. Shadowing starts a new
run. `Analysis.FunctionGroups` records only runs that need forward cells;
see [checked function scope](../../docs/reference/language-spec.md#functions).
General forward references remain unsupported.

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
path-dependent; subsequent use requires a definite declaration. Logical short circuit has the
same join rule. This deliberately rejects some dynamically valid code.
No arbitrary choice of a branch, implicit Any, or runtime name search
stands in for a unique lexical binding. Repeated while-condition declarations that escape the expression are
diagnosed; per-iteration/local declarations are supported. HashMap pairs
are analyzed key then value in their ordered AST sequence, including
macro-generated pairs with identical source spans.

Direct functions, known immutable aliases and builtins have known
argument modes. For mutable or higher-order callable values, modes are
explicitly unresolved; the resolver produces candidate thunk frames.
For checked calls, the checker compares the selected callable's
modes with the provisional lexical resolution, then rebuilds the analysis
from the original session state when they differ. This restores exact
eager/deferred frames, bindings and captures without executing source.
A provisional eager interpretation is also tried for candidate boundary
errors, and accepted only after checking the actual modes. The retry is
bounded; a mode-dependent lexical error that prevents discovery of the
callable can still require an explicit callable binding. Declarations
escaping a candidate argument, return and cross-boundary loop control
require a definite mode. By-name arguments are analyzed even if
not forced, so an unused missing identifier is not statically accepted.
These are conservative checker boundaries, not changes to dynamic execution.

## Checked call operations

Only the final successful type check normalizes `Analysis.Calls`. Consumers
use the selected kind, callee, binding and signature rather than deciding
from bracket syntax or a member name. The original call remains the key for
source spans and ordered operands; `Origin` links lexical macro expansions.
See [checked calls](../../docs/design/checked-calls.md) for the consumer
boundaries, measurements and migration decision.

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
Diagnostics are
source-located.

The resolver does not perform type inference, evaluate truthiness of
general expressions, infer arbitrary call modes, or provide a complete
CFG/definite-return analysis. The semantic boundary tests are deliberately
separate from dynamic conformance fixtures.

## Bound method values

Only receiver typing can distinguish a method selection from a field read.
For a checked selection, the checker rewrites the receiver into a single
match binding captured by a forwarding closure. The generated method call
uses the normal dispatch, argument and capture rules. Resolve this tree
from the original submission state, including module export identities.
A local method binder obtains its constraints from the selected declaration
in that pass. No new runtime registry or bytecode instruction is needed.

## Interface-constrained calls

Checked analysis records a required method contract at each constrained
call and the concrete binding witnesses for discharged instantiation
obligations. Empty impls on built-ins register supported operations against
a locally declared contract. All explicit impls use receiver and contract
identity, with an immutable declaration-order snapshot. Completion
markers ensure unexecuted impl blocks cannot satisfy later REPL obligations.
Concrete calls retain their statically selected lexical
binding. Built-in calls in a specialized body use the registered operation.
The receiver's nominal declaration identity and method name select an
executed method from an append-only, session-local registry. Entries
retain their lexical closures; unexecuted declarations are not installed.
Dispatch does not fall back to fields, free functions, or unrelated methods.
See [interface constraints](../../docs/reference/interface-constraints.md).

Module-qualified type expressions resolve the namespace's lexical binding ID
without a runtime read or capture. Synthetic final module export tuples
record type-only identifiers separately from value references. The checker
validates those entries and publishes their descriptors; lowering erases
them from runtime storage.

Imported method calls and imported conformance witnesses are separate IR
entries carrying checked receiver identities and signatures, never another
source unit's lexical binding IDs. Direct immutable root import declarations
are identified by lexical resolution and checked before their public method
metadata is activated. Interface qualification uses the existing lexical
type-qualifier side table.

Member brackets retain deferred type/value interpretations when both are
syntactically possible. Lexical resolution records type qualifiers and
value-coordinate diagnostics/captures separately; checked receiver typing
selects the interpretation. Read-only value-coordinate syntax permits
this deferral without changing control flow or declarations. Macro-expanded
coordinates that are no longer read-only retain ordinary index semantics.
Only the selected value-coordinate captures become part of the checked
frame, and the interpreter erases only selected type applications.
