# Static checker — incremental M4 implementation (#255–#257)

`semantic.Check(program, previous)` accepts successfully parsed, macro-expanded
syntax. It performs name resolution and static checking without executing
user expressions or invoking I/O. The returned `Analysis.Types`,
`BindingTypes`, `Operations` and `ResultType` are tied to the expanded AST;
`Next` is a typed lexical snapshot only on success. `State.LookupType`
exposes accepted visible binding types. The interpreter and CLI `check`
remain dynamic/syntax-only; typed execution and REPL reconciliation are #259.

## Scalar rules

- Default literals: `i64`, `f64`, `Bool`, `String`, `Unit`.
- A direct integer literal in an expected `f64` position may fit exactly.
  A backend must honor the recorded type instead of simply evaluating the
  integer AST as an integer. Non-exact fitting is a diagnostic; general
  numeric assignments do not implicitly convert. Other widths await #267.
- Bindings retain their declaration type. Immutable assignments are rejected
  by name resolution; mutable and compound assignments must preserve that
  type. Shadowing creates a fresh binding ID.
- Mixed arithmetic/comparisons use the existing `types.Binary` operation
  modes. Conditions, `!`, `&&`, `||` require Bool in the static checker.
  Retaining runtime truthiness would accept bugs such as `if (none())`
  (None is truthy). Dynamic execution retains its existing truthiness;
  migrate to explicit predicates/comparisons before enabling typed mode.
- With else, if joins the normal branch types; without else it yields Unit
  on normal completion. Return, break and continue have no normal value
  (`Never`); loops normally yield Unit. Return values join with normal
  function completion. Analysis is conservative, not a complete CFG:
  unreachable statements are still checked, and infinite loops are not proved.

## Collections and tagged values

Source-facing types use square brackets. Internal IDs are unchanged.
Array and HashMap literals join heterogeneous element/key/value types;
empty literals need context, except `push([], value)` can infer its element.
Expected collection types flow into their elements. HashMap key types must
consist entirely of hashable scalar types (i64, Bool, String). Constructors
are invariant on assignment. `push` may widen a fresh array without changing
the input binding's type.

Direct indexing returns `T | None`; `get` returns `Option[T]`. `first` and
`last` return `Option[T]`. A stored None remains distinguishable via `get`.
There is no implicit unwrap or automatic flow narrowing. Use
`unwrap_or(get(a, i), fallback)` when a fallback is wanted. Its result
joins the present/success payload and the eager fallback.

`some` infers the payload or uses an expected Option; `none()` has type
None and may widen to Option[T]. `ok` and `err` without context use Never
for their uninhabited arm; with an expected Result they use its payload
types. Result chaining joins the payload types of the active/inactive
branches. `map`, `filter`, `sort`, `and_then` and `or_else` check callback
parameters and results; callback inputs are already evaluated values.

## Functions and remaining boundaries

Annotated parameters and expected callable types supply local parameter
types; a function result can be inferred from returns and normal completion.
A recursive direct declaration needs a known signature before its body.
Captured variables use the same BindingID/type as the original declaration.
Lazy parameters are part of the callable type; delayed arguments are checked
with a separate return boundary. The checker does not force their evaluation.

The first rank-1 inference slice generalizes direct, immutable, unannotated
top-level function declarations. Unannotated parameters become distinct type
variables, and a scheme explicitly quantifies variables appearing in parameters.
Every call uses a fresh instantiation and the structural equality solver.
The callee's fresh variables are flexible, but enclosing generic variables
are rigid: generic-to-generic calls compose without specializing the caller.
An expected result can provide a fitting hint. For example,
`let id = fn(x) { x }; id(1); id("text")` checks both calls independently.
A polymorphic function may also be specialized by a concrete callable
annotation or a typed callback. `BindingSchemes`, `State.LookupScheme` and
`ResultScheme` distinguish quantified signatures from monomorphic types.
Scheme display uses deterministic parameter names, not internal variable IDs.
`CallModes` records inferred eager/lazy modes; the resolver's candidate
frames are deliberately not relocated by this pass.

The initial value restriction excludes mutable bindings, non-top-level
generalization and arbitrary function-valued expressions. Unsupported
overload constraints (such as `fn(x, y) { x + y }`) require annotations;
generic recursion, explicit generic declaration syntax, flow narrowing,
typed module imports, first-class polymorphic builtins and candidate-frame
lowering remain future work. General forward declarations are not added:
mutual recursion is expressible via explicitly typed mutable callable cells,
consistent with the existing lexical/runtime rules.
Unsupported constructs receive diagnostics rather than falling back to Any.
The full engine and Compiler/VM integration is intentionally separate.

Tests: `semantic/typecheck_test.go` exercises the expanded-AST static API
independently of the dynamic runtime conformance suite.
