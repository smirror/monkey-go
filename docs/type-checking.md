# Static type checking (initial analysis, #255–#257)

This opt-in analysis consumes the type syntax and shared semantic IR. It
does not execute user code. Opt-in typed run and REPL use the same checker;
ordinary check remains syntax/macro-only. Go hosts can use
`engine.AnalyzeTypes(filename, source)` for a single source unit.
`typecheck.Check(expandedProgram, previousState)` also supports persistent
lexical/type snapshots, committed only on success.

## Core rules

- Annotation syntax uses square brackets (Python style): `let xs: Array[i64] = []`,
  `let m: HashMap[String, i64] = {}`, `fn(x: i64) -> i64 { x }`. Unannotated
  literals infer i64, f64, Bool, String or Unit. A direct integer literal,
  including unary minus on a literal, may fit a supported expected integer
  type within range or a float type when exactly representable. Decimal
  float literals may fit f32 by direct binary32 rounding. Other numeric assignments require explicit
  conversion. The checked AST records the target type for typed lowering.
  Other fixed widths are deferred; see [fixed-width numbers](fixed-numeric.md).
- Mutable bindings retain their declared/inferred type. Shadowing creates a
  new binding ID. Static conditions and logical operands require Bool.
  Unchecked execution retains truthiness during migration. Existing mixed
  arithmetic promotion/comparison behavior is unchanged.
- A branch with else joins normal result types; an if without else has Unit
  on normal completion. Return and loop controls have Never as their local
  result. Return types are joined with normal completion, conservatively
  checking unreachable syntax too. The current name resolver's conservative
  path-dependent binding rules remain in force.
- Tuples have fixed-length positional types, written `Tuple[i64, String]`.
  A comma distinguishes a tuple literal from grouping; singleton tuples use
  `(x,)` and empty parentheses remain Unit. Destructuring let supports
  nested tuples, wildcards and Unit with irrefutable shape checking. See [tuple types](tuple-types.md).
- Arrays infer a common element type or a union. HashMap keys/values are
  inferred separately; keys must be hashable (supported integers, Bool, String and unions
  of these). Empty collections need an expected type or subsequent type
  constraints. Mutable collections are invariant. Non-destructive push may
  return a widened array. No implicit conversion or deep copying is required.
- Array, String and HashMap direct indexing returns T | None, even for
  literal indices; get() returns Option[T]. Fixed tuple literal positions
  can be resolved exactly; computed positions include None. Some(None) is distinct from absence. No implicit unwrapping.
  Immutable Option/Result payloads can widen; ok/err without context use
  Never for the inactive tag's payload. unwrapOr() joins fallback and payload.
- Function parameters infer from an expected callable signature, direct
  argument types, annotations or equality constraints. Unresolved arithmetic
  overloads require annotation rather than guessing i64. Recursion uses a
  provisional signature and may require explicit result/parameter types.
  Direct immutable function literals may generalize unresolved signature
  variables not captured from an outer environment. Uses instantiate fresh
  variables. Proven quantified callables survive immutable aliases and
  annotated higher-rank boundaries. Mutable cells are not implicitly generalized.
  Higher-order callbacks use input types as contextual parameter types.
  By-name arguments check their deferred result, including local returns.
- Builtin signatures are checked without executing callbacks or I/O. Dynamic
  imports, general overloaded builtin values/aliases, broad overload solving
  and full definite-return analysis are not implemented in this slice.
  Explicit named generic declarations and same-instantiation recursion are
  supported; see [explicit generics](explicit-generics.md). Typed direct
  callback literals and callable bindings are supported; builtin-as-value
  signatures need further work.

## Flow-sensitive narrowing (#258, first slice)

Stable immutable, eager bindings may acquire a narrower read type from
`x == none()`, `x != none()`, `x.isSome()`, or `x.isOk()` using the
resolved intrinsic method identities. Negation, short-circuit and/or, both if branches,
early exits, and the true path of while conditions propagate those facts.
At a normal control-flow join only facts supported by all remaining paths
survive. These facts do not alter a binding's declared type or persist
across submissions. Unordered hash pairs, function and thunk bodies,
and loop bodies do not leak their path assumptions into their enclosing flow.

A direct lookup of type `T | None` can be used as T after a successful
presence guard. A tagged Option remains tagged; presence checks do not
implicitly extract its payload. A failed presence test narrows it to None.
Result tag guards narrow the inactive payload to Never. Predicates and
unwrapOr() also accept unions of their supported tagged alternatives.

Non-global mutable local, parameter and iteration bindings may narrow if
they are not captured by any closure or deferred/candidate frame. Assignment
checks against the declared type and invalidates the read refinement.
A condition cannot reintroduce a fact for a cell it writes. Loop backedges
and unordered hash pairs conservatively discard mutable facts. Captured,
global mutable, recursive and by-name bindings, repeated index/call
expressions and unresolved generic types remain excluded. Tagged patterns safely extract Option and Result payloads with exhaustiveness
checks. See [pattern matching](pattern-matching.md). User-defined predicates,
other structural patterns and broader effect analysis are separate. Scalar literals
also participate in match coverage.
Contradictory branches are still checked.

## Compiler interface and limits

Analysis.Types and Analysis.BindingTypes hold resolved types tied to the
expanded AST on success. The result also records generalized type variable
identities, binary operation modes and resolved argument modes. Generalized
functions still require instantiation/lowering. Semantic candidate frames
for unknown callable modes need final lowering before bytecode compilation.
The opt-in typed interpreter reconciles runtime state against actual
executed declaration identities; see [typed execution](typed-execution.md). This pass is not a runtime safety
guarantee for unchecked execution. Type diagnostics are source-located.

The internal type ID encoding remains separate from source syntax.
`typecheck.Display` presents square-bracket descriptors for diagnostics
(e.g. Array[i64], Union[None,i64]). Runtime type() still reports object tags.

See [higher-rank callable types](higher-rank-types.md) for explicit quantified
annotations. Decisions 4/5 remain provisional; no general overload solving
or automatic higher-rank inference is introduced.

Type aliases are closed, declaration-ordered, top-level compile-time names;
see [type declarations](type-declarations.md).

Comma-separated multidimensional subscripts traverse the element types of
nested collections. A read returns the leaf type or None if any coordinate
is absent. Indexed assignments check the stored element type rather than
the optional read result. Consecutive subscripts are rejected in the parser.
See [value updates](value-updates.md).

Postfix `?` is checked only in a function with a known Option or Result
result. It does not infer that result type or convert failure payloads.
See [failure propagation](failure-propagation.md).

Explicit shared state is provided by Ref[T]; its payload is invariant.
See [shared references](ref-types.md) for creation, reading and writing.

Matrix[T] is a separate invariant structural constructor with runtime
shape. Its two integer coordinates yield T | None, and its mutable-root
element assignments check T. Rectangular literals infer their element type
or receive a contextual Matrix[T] annotation. See [matrix types](matrix-types.md).

Assignment paths may traverse record fields as well as indexed storage.
The checker uses the declared field type, not a nullable intermediate
read; only actual existing storage is traversed at runtime. The root must
be mutable and each step must be type-correct.

## Compile-time constants

Const initializers undergo normal static typing and bounded, pure constant
evaluation during checking. The initializer must resolve to a closed type;
empty collections require an annotation. Other code is still never executed
during analysis. See [compile-time constants](constants.md).

Enum declarations define nominal, closed types with zero or more typed
payload positions per variant. Qualified constructors check exact arity and
contextual payload types; qualified patterns resolve declaration identity,
not just tag spelling. Coverage shares the existing product-region algorithm.
See [enum types](enum-types.md).

Member expressions use a single dot. Semantic resolution records type
qualifiers separately from runtime receiver references; checked lowering
uses that decision and the nominal layout. A visible type/value spelling
collision is a diagnostic in member expressions. See
[member access](member-access.md).

User-defined method declarations use ordinary function body checking
with an inferred nominal receiver type and a closed monomorphic
signature. Member calls record the exact selected private binding ID;
there is no name-based fallback or implicit receiver update. See
[user-defined methods](user-methods.md).

## Interface constraints

Closed structural method requirements may constrain quantified type parameters
with `T: InterfaceName`. Generic bodies are checked against the contract;
all inferred or explicit instantiations are verified against the nominal
method set visible at that site. Type-only obligations survive higher-order
specialization, and checked IR records concrete method binding witnesses.
See [interface constraints](interface-constraints.md).
