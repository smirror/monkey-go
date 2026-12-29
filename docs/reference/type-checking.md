# Static type checking

Use `--types` with `check`, `run` or `repl` to check source before execution.
Ordinary `check` checks syntax and macro expansion and rejects unresolved
[typed holes](#typed-holes), but does not infer types. See [typed execution](typed-execution.md).
`check --types` reports [pattern warnings](pattern-matching.md) and
[typed `self` warnings](member-access.md#inherent-implementations) on
standard error for the entry file and its checked imports. Warnings alone do not
cause a nonzero exit status. The language server shows warnings in the
corresponding open document.

```monkey
let name: String = "Monkey";
let xs: Array<i64> = [1, 2];
let add = fn(a: i64, b: i64) -> i64 { a + b };
```

## Typed holes

Write `?name` where an expression is missing. For example, save the following
as `id.mk` and run `monkey check --types id.mk`:

```text
fn id<T>(x: T) -> T { ?body }
```

The diagnostic points at `?body` (line 1, column 23):

```text
typed hole ?body: expected T; in scope: id: fn(T)->T, x: T
```

The language server publishes the same information as an error. Replacing
`?body` with `x` completes the function without specializing `T` to a concrete
type. The checker does not generate code or run candidate expressions.

```monkey
fn id<T>(x: T) -> T { x }
(id(42), id(true))
```

Holes also work in separate branches of an unfinished definition:

```text
fn choose(flag: Bool, x: i64) -> i64 {
    if flag { ?yes } else { ?no }
}
```

- Each occurrence is independent, even if names repeat. Here both branches
  expect `i64`. An unconstrained `?todo` reports `cannot infer expected type`;
  later constraints can supply a type, as in `let x = ?todo; let y: Bool = x`.
  An unresolved part of a displayed type is written `<unresolved>`.
- Names are listed alphabetically at the hole's location. A nearer declaration
  hides an outer one. Branch-local type narrowing applies. Builtin fallbacks,
  generated names and bindings not definitely in scope are omitted.
- Put an identifier immediately after `?`, without a space or comment. A
  question mark after an expression still means [failure propagation](failure-propagation.md),
  and `T?` in a type still means an optional type. `fmt` preserves these forms.
- A hole is not a value, a default, or proof of a contract. Even unreachable
  holes prevent a successful check, execution, bytecode compilation or
  verification. An incomplete submission does not update the checked REPL.
  A hole in a macro definition or argument discarded during expansion still
  prevents success, but has no expanded typing context to report.
  Parse or name resolution errors can prevent detailed type inference;
  correct those errors first.

## Core rules

- Annotation syntax uses angle brackets: `let xs: Array<i64> = []`,
  `let m: HashMap<String, i64> = {}`, `fn(x: i64) -> i64 { x }`. Unannotated
  literals infer i64, f64, Bool, String or Unit. A direct integer literal,
  including unary minus on a literal, may fit a supported expected integer
  type within range or a float type when exactly representable. Decimal
  float literals may fit f32 by direct binary32 rounding. Other numeric assignments require explicit
  conversion. See [fixed-width numbers](fixed-numeric.md) for supported numeric types.
- Mutable bindings retain their declared/inferred type. Shadowing declares a new binding. Static conditions and logical operands require Bool.
  Unchecked execution retains truthiness in dynamic mode. Existing mixed
  arithmetic promotion/comparison behavior is unchanged.
- A branch with else joins normal result types; an if without else has Unit
  on normal completion. Return and loop controls have Never as their local
  result. Return types are joined with normal completion, conservatively
  checking unreachable syntax too. The current name resolver's conservative
  path-dependent binding rules remain in force.
- Tuples have fixed-length positional types, written `Tuple<i64, String>`.
  A comma distinguishes a tuple literal from grouping; singleton tuples use
  `(x,)` and empty parentheses remain Unit. Destructuring let supports
  nested tuples, wildcards and Unit with irrefutable shape checking. See [tuple types](tuple-types.md).
- Arrays infer a common element type or a union. HashMap keys/values are
  inferred separately; keys must be hashable (integers, Bool, String, their defined
  types and unions of hashable keys). Empty collections need an expected type or subsequent type
  constraints. Mutable collections are invariant. Non-destructive push may
  return a widened array. No implicit conversion or deep copying is required.
- Array, String and HashMap direct indexing returns T | None, even for
  literal indices; get() returns Option&lt;T>. Fixed tuple literal positions
  can be resolved exactly; computed positions include None. Some(None) is distinct from absence. No implicit unwrapping.
  Immutable Option/Result payloads can widen; ok/err without context use
  Never for the inactive tag's payload. unwrapOr() joins fallback and payload.
- Function parameters infer from an expected callable signature, direct
  argument types, annotations or equality constraints. Overloaded arithmetic,
  bitwise and ordering expressions can use later calls in the same submission.
  For example, `fn add(x,y){ x+y }; add(1,2.5)` infers `fn(i64,f64)->f64`.
  Operands of one pending overload share a single signature across all uses.
  A result annotation of `i64` fixes both operands of `+`. With only `f64`
  as the result, mixed inputs are also possible and need more context.
  The checker rejects ambiguous or conflicting uses before executing any code.
  Recursive calls use provisional monomorphic signatures. In a
  [function group](language-spec.md#functions), a return annotation fixes
  that function's result and its body must agree. For unannotated results,
  the checker joins explicit returns and normal tail expressions. A cycle
  of direct return alternatives takes the least union of its base cases:
  `R = i64 | S`, `S = R` gives `i64` for both. A pure forwarding cycle with
  no base case gives `Never` (this is not a termination check). An input
  or captured value used as a base case retains its own type. Using a
  recursive result as an argument or assigning it to a cell checks that
  result after inference, not the other way around. For example,
  `fn f(x,n:i64){if n==0{x}else{f(f(x,n-1),n-1)}}` preserves the type of `x`,
  whereas `fn f(n:i64){f(f(n))}` has result `Never`, not `i64`.
  A generic identity function preserves the recursive result dependency:
  `fn id(x){x}; fn f(n:i64){if n==0{1}else{id(f(n-1))}}` returns `i64`.
  Discarding the result of an unconditional recursive call does not make
  the following statement reachable: `fn f(n:i64){let x=n;f(x);42}`
  has result `Never`. This applies independently to each member of a group:
  in `fn a(n:i64){if n==0{1}else{b(n)}}; fn b(n:i64){b(n);a(n)}`,
  `a` returns `i64`, but `b` has result `Never` in either declaration order.
  Calls through immutable local aliases (`let again=b; again(n)`) preserve
  this behavior, including `let again=if n==2{b}else{b}` when all normal
  branches select the same function. Fixed tuple projections like
  `let again=(b,0)[0]` and immutable tuple destructuring also preserve the
  target. A mutable variable is not assumed to keep its initial target.
  Reachability also applies within a function. With the same `b`, the body
  `if n==0{return 1}; b(n); true` returns only `i64`: the early return is
  reachable, but the call to `b` cannot reach the `Bool` tail. This holds
  inside composite values too: `(if n==0{1}else{b(n);true},0)` has type
  `Tuple<i64,i64>`. Replacing `b(n);true` with `flag(b(n))` gives the same
  result for `fn flag(x:i64){true}`: the argument must finish before `flag`
  runs. A `lazy` parameter does not impose that requirement.
  For `&&` and `||`, only a literal `true` or `false` on the left determines
  whether the right operand must run (`true && f()`, `false || f()`) or is
  skipped (`false && f()`, `true || f()`). Other left operands, including
  named constants, allow both paths. A required non-returning operand makes
  the expression `Never`; a skipped operand is still type-checked but cannot
  contribute a return. For strict binary operations the other operand must
  still support the operator: `spin()+1` has type `Never` when `spin()` never
  returns, but `spin()+true` is a type error. If call modes, input types or
  non-returning expression sites do not stabilize within four checking
  passes, add an explicit annotation.
  A non-returning callee cannot evaluate its arguments, but their internal
  type errors are still checked. Calls whose results are discarded do not
  equate the callers' return types.
  An occurrence under a constructor on a result cycle, such as
  `R = i64 | Array<R>`, is an infinite type, not `Never`. Use an explicitly
  declared recursive enum or struct, construct its variants or fields and
  annotate the result. Inferred recursive result identities over 64 KiB
  are rejected rather than truncated. Annotate ambiguous parameters or
  results when constraints do not determine a single signature. Mutually
  recursive functions are not generalized independently; explicit generic
  self-recursion still requires the same instantiation.
  Direct immutable function literals may generalize independent signature
  variables not captured from an outer environment. Uses instantiate fresh
  variables. Proven quantified callables survive immutable aliases and
  annotated higher-rank boundaries. Mutable cells are not implicitly generalized.
  Higher-order callbacks use input types as contextual parameter types.
  By-name arguments check their deferred result, including local returns.
- When a receiver, iterable, match subject or callable needs more context,
  a later call in the same submission can supply its type. For example,
  `fn size(xs){xs.len()}; size([1,2]); size(["a"])` only requires an array
  constructor. Sorting without a comparator also needs the element type.
  `fn apply(f){f(1)}; apply(fn(x){x})` uses the supplied callable's arity
  and evaluation modes. The checker rechecks the original submission before
  committing any bindings, using up to four passes per tree including
  argument-mode resolution. When type information identifies
  [bound methods](user-methods.md#bound-method-values), the checker expands
  them to closures and checks the expanded tree from the same initial state.
  Neither phase executes user code. Annotate parameters for ambiguous receivers, conflicting
  calls, or definitions that need to stand alone in a REPL submission.
  Explicit generic binders stay rigid.
- Builtin signatures are checked without executing callbacks or I/O. Computed
  import paths, general overloaded builtin values/aliases (except contextual unary int/float/string conversions), broad overload solving
  and full definite-return analysis are not supported.
  Explicit named generic declarations and same-instantiation recursion are
  supported. Parameter and result annotations may be omitted when inference
  determines the signature using concrete types or declared rigid parameters. See [explicit generics](explicit-generics.md). Typed direct
  callback literals and callable bindings are supported; builtin-as-value
  signatures need further work.

## Flow-sensitive narrowing

Stable immutable, eager bindings may acquire a narrower read type from
`x == Option.None`, `x != Option.None`, `x.isSome()`, or `x.isOk()` using the
resolved intrinsic method identities. Negation, short-circuit and/or, both if branches,
early exits, and the true path of while conditions propagate those facts.
At a normal control-flow join only facts supported by all remaining paths
survive. These facts do not alter a binding's declared type or persist
across submissions. Function and thunk bodies,
and loop bodies do not leak their path assumptions into their enclosing flow.

A direct lookup of type `T | None` can be used as T after a successful
presence guard. A tagged Option remains tagged; presence checks do not
implicitly extract its payload. A failed presence test narrows it to None.
Result tag guards narrow the inactive payload to Never. Predicates and
unwrapOr() also accept unions of their supported tagged alternatives.

Non-global mutable local, parameter and iteration bindings may narrow if
they are not captured by closures or deferred arguments. Assignment
checks against the declared type and invalidates the read refinement.
A condition cannot reintroduce a fact for a cell it writes. Loop backedges conservatively discard mutable facts. Captured,
global mutable, recursive and by-name bindings, repeated index/call
expressions and unresolved generic types remain excluded. Tagged patterns safely extract Option and Result payloads with exhaustiveness
checks. See [pattern matching](pattern-matching.md). User-defined predicates do not introduce narrowing facts. Scalar literals
also participate in match coverage.
Contradictory branches are still checked.

## Additional type rules

Types include Bool, String, Unit, None, Never, Range, numeric types,
Array&lt;T>, HashMap&lt;K,V>, Option&lt;T>, Result&lt;T,E>, Tuple&lt;T, ...>, Matrix&lt;T>,
Tensor&lt;T>, Tensor&lt;T,N>, Iterator&lt;T>, Stream&lt;T>, dynamic interfaces,
function signatures, unions and declared nominal types. Never
denotes an expression with no normal result. Unions flatten nested unions,
deduplicate members, and omit Never. Assignability supports identical
types, widening to a containing union, Never, and None to Option&lt;T>.
Mutable containers are invariant. General overload
solving and automatic higher-rank inference are not supported; use explicit
annotations where necessary. See [higher-rank callable types](higher-rank-types.md).

`type Name Base` introduces an independent type, not an alias. See
[type declarations](type-declarations.md) for conversions and forward
references in declaration groups.

Comma-separated and consecutive subscripts traverse the element types of
nested collections. A read returns the leaf type or None if any coordinate
is absent. Indexed assignments check the stored element type rather than
the optional read result. `a[i][j]` is checked as `a[i, j]`, not as a
second lookup on the possibly absent result of `a[i]`. For `a: [[T]]`,
`a[i][:]` returns `[T] | None`: a missing lookup skips the bounds.
`m[lo:hi, left:right]` on `Matrix<T>` retains `Matrix<T>`, even for empty
ranges. Each supplied bound must be `i64`.
See [value updates](value-updates.md).

Postfix `?` is checked only in a function with a known Option or Result
result. It does not infer that result type or convert failure payloads.
See [failure propagation](failure-propagation.md).

Shared lexical state is available through closures capturing mutable bindings.
See [shared state](ref-types.md).

`Matrix<T>` is another spelling of `Tensor<T, 2>` with an
invariant element type and runtime shape. Its two integer coordinates yield T | None, and its mutable-root
element assignments check T. Rectangular literals infer their element type
or receive a contextual Matrix&lt;T> annotation. See [matrix types](matrix-types.md).

Assignment paths may traverse record fields as well as indexed storage.
The checker uses the declared field type, not a nullable intermediate
read; only actual existing storage is traversed at runtime. The root must
be mutable and each step must be type-correct.

## Compile-time constants

Const initializers undergo normal static typing and bounded, pure constant
evaluation during checking. The initializer must resolve to a closed type;
empty collections require an annotation. Other code is still never executed
during analysis. See [compile-time constants](constants.md).

Enum declarations define nominal types with zero or more typed
payload positions per variant. Qualified constructors check exact arity and
contextual payload types; qualified patterns resolve declaration identity,
not just tag spelling. Coverage checks combinations of payload patterns.
See [enum types](enum-types.md).

Member expressions use a single dot for both type qualification and value access. A visible type/value spelling
collision is a diagnostic in member expressions. See
[member access](member-access.md).

User-defined method declarations use ordinary function body checking
with a nominal receiver. Generic receivers and method-local type arguments
are specialized for checked calls. There is no implicit receiver update. See
[user-defined methods](user-methods.md).

## Interface constraints

Closed nominal interface contracts may constrain quantified type parameters
with `T: InterfaceName` or `T: Reader + Writer`. Generic bodies are checked against the contract.
All inferred or explicit instantiations require an explicit implementation
visible at that site. Bounds remain in effect through higher-order
specialization. See [interface constraints](interface-constraints.md).

Generic Struct and Enum applications retain declaration identity and invariant
type arguments. Constructor inference uses payloads and expected types;
checked runtime layouts must be concrete. See [named types](type-declarations.md).

Literal-path imports in checked sessions can expose a statically typed,
immutable module namespace. Each export has its own closed type; module
source must be granted and checked before execution. See
[typed modules](typed-modules.md).
