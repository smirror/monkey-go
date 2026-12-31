# Function verification

By default `verify` checks safety and optional contracts using SMT. It sends
SMT-LIB to Z3, using inline clauses or separate predicate functions. Install
Z3 and make `z3` available on PATH for this mode. You do not need Z3 for
`verify --total` or to run, check or build Monkey.

## Structural termination

Save this program as `list.mk`:

```monkey
enum List { Nil, Cons(i64, List) }

fn length(xs: List) -> i64 {
    match xs {
        List.Nil => 0,
        List.Cons(_, tail) => 1 + length(tail),
    }
}

fn size(xs: List) -> i64 { length(xs) }
```

```sh
./monkey verify --total --function size list.mk
```

```text
size: structurally terminating; matches exhaustive; arithmetic safety not checked
```

`--total` checks only the selected function and its direct and transitive
callees after normal static checking of the file. It never runs the program.
The [pattern checker](pattern-matching.md#coverage) already reports a missing
`List.Nil` arm at the match; guarded arms alone do not cover a case.
Replacing `length(tail)` with `length(xs)` reports the recursive call and
also prevents `size` from passing. Ordinary functions need no annotation and
can still recurse without this check.

For finite inputs, every self call must pass a **proper part of the same
parameter in the same position**. Other arguments can change. The checker
tracks nested pattern binders, struct fields and immutable aliases by binding
identity. A bare binder names the entire subject. Matching a newly built
value, rebuilding a list or decrementing a number does not establish descent.
All branches, guards and arguments are checked, even in dead code.

Use immutable top-level monomorphic functions in the entry file with eager,
immutable parameters. The pure subset includes literals, operators, `if`,
`match`, immutable locals, returns, tuples, records and tagged constructors.
Mutual recursion, indirect calls, methods, calls into modules, loops, mutation,
I/O, captures of nonlocal data and unsupported syntax give **unknown** and a
nonzero exit. Functions with `requires` are rejected even as helpers. The
check neither assumes nor proves `ensures`.

Success rules out unbounded recursion in this subset, **not** runtime errors
or resource exhaustion. For example, `fn divide(x:i64) { 1/x }` passes this
check but fails SMT safety at zero. Even `1 + length(tail)` could overflow.
Run ordinary `verify` separately for arithmetic safety where supported.
`--total` accepts only `--function` and an optional `--module-root` for static
checking, not SMT flags such as `--max-recursion-depth`. A successful
[bounded verification](#bounded-recursion) is never used as a structural proof.

## Verify arithmetic safety

```monkey
fn difference(a: u64, b: u64) {
    a - b
}
```

```sh
./monkey verify --function difference program.mk
```

The verifier checks every valid input of the declared parameter types.
This example fails because a smaller a can underflow when subtracting b.

## Preconditions and postconditions

```text
fn withdraw(balance: u64, amount: u64) -> u64
    requires { amount <= balance }
    ensures(result) { result + amount == balance }
{ balance - amount }
```

```sh
./monkey verify --function withdraw program.mk
```

See [function syntax](language-spec.md#functions) for the inline expression
subset. For reusable predicates or specifications with helper calls, select ordinary
functions by name in the entry file. The following program has the same
proof obligations.

```monkey
fn allowed(balance: u64, amount: u64) {
    amount <= balance
}

fn withdraw(balance: u64, amount: u64) {
    balance - amount
}

fn conserved(balance: u64, amount: u64, result: u64) {
    result + amount == balance
}
```

```sh
./monkey verify --function withdraw --requires allowed --ensures conserved program.mk
```

A precondition takes the same arguments as the selected function.
A postcondition takes those arguments followed by its result. Both must
return Bool. The precondition must itself be safe for all inputs. For
every input satisfying it, the selected function and postcondition must
finish without arithmetic errors, and the postcondition must be true.

You may provide one clause inline and the other by flag. Specifying the
same clause twice is an error. With `--prove`, a Bool result must also be
true. Only the selected function contributes a contract. Calls, including
calls into granted modules, expand the checked bodies without assuming
their contracts. Callers must establish preconditions independently.
Neither the interpreter nor the VM evaluates a clause.

After a successful proof, additional solver queries share the remaining
`--timeout` budget. They use the selected function's input and result types
even when an external predicate accepts a wider union.

- `requires: satisfiable` means that at least one valid input satisfies the
  precondition. An **empty domain** makes the proof vacuous. In that case
  the CLI skips the postcondition probe.
- `ensures: unconstrained` means that the postcondition is safe and true
  for every input and arbitrary result, independent of both the body and
  the precondition. `ensures: checked` only rules out that particular
  weakness. A predicate can still be too weak for the intended behavior.
- An inconclusive probe reports **unknown**. These observations leave the
  main proof status and exit code unchanged. `--emit-smt` exports only the
  main query and skips the probes.

## Checking an Option result

```text
fn lookup(x: i64) -> Option<i64>
    ensures(r) {
        r.isSome() == (x >= -3 && x < 3) &&
        (r.unwrapOr(-1) == 0) == (x == -2 || x == 1)
    }
{ [10, 0, 30].get(x) }
```

Run `./monkey verify --function lookup program.mk`. The first comparison
checks exactly which indices are present. The second checks which ones
store zero. Together they distinguish `Some(0)` from `None`. They leave
the other two values unspecified. The fallback in `unwrapOr` is eager,
so `r.unwrapOr(1 / 0)` fails verification even when `r` holds a value.

## CI

```sh
./monkey verify --function withdraw --requires allowed --ensures conserved --timeout 30s program.mk
```

In SMT solving mode, only a successful UNSAT response exits with status 0. A counterexample,
unknown, timeout, missing solver, unsupported feature or solver error
exits nonzero. SAT results include input values when the solver can retrieve
them. `--emit-smt` explicitly exports a query without solving; its exit
status does not indicate a proof.

## Floating-point verification

Same-width `f32` and `f64` parameters/results and arithmetic use IEEE 754
floating-point sorts, round-to-nearest ties-to-even, and exact encoded
literal bits. The verifier restricts inputs to finite values and checks
for non-finite intermediate results and division by either signed zero.
Subnormal results and rounding are permitted, not modeled as exact real
arithmetic. Numeric comparisons preserve represented values exactly across widths:
binary32 widens losslessly to binary64, and mixed integer/float comparisons
use exact reals under finite-value guards. Default-width i64/f64 arithmetic
uses the existing rounded i64-to-f64 promotion. Other mixed-width arithmetic
remain unsupported without explicit conversion. Numeric and boolean inputs can
be explicitly converted to supported integers and floats; integer conversion
truncates toward zero and checks the target range, float conversion uses
IEEE round-to-nearest ties-to-even and rejects non-finite results. Direct
conversions do not model symbolic string parsing. See [concrete generic
calls](#concrete-generic-calls) for numeric `parse` on literal inputs.
SMT queries involving floats can be more expensive; unknown and timeout
remain non-proofs.

## Supported subset

Verification performs static checking without executing source. Select a
top-level immutable monomorphic function using `--function`. The selected
function and its direct calls must use immutable eager supported
parameters and results. Supported operations include integer
arithmetic and comparisons, boolean logic, short-circuit operators, if/else
expressions, immutable local bindings and statement-level returns. Integer
widths and overflow checks match the typed interpreter; signed division
truncates toward zero and remainder follows the dividend's sign.
Integer bit operations convert to N-bit vectors and restore the signed or
unsigned mathematical value. Shifts check both count bounds. Left shift
must round-trip through the corresponding right shift to rule out overflow.
A reachable invalid shift is a counterexample even when its result is unused.

The CLI and `verify.Build` reject unbounded recursion and loops. See the
[opt-in induction API](#induction-and-termination) for the exception.
Escaping references, nonlocal mutation, I/O, open generic targets and other
unsupported expressions are rejected, including in unreachable branches.
For [unknown calls](verification-opaque.md), the verifier can instead check
that an invocation is unreachable. Verification is for the selected function
under its input assumptions, not for module initialization, arbitrary callers
or the entire program. The current backend trusts the translation and Z3's
result; it is not an independently checked proof certificate.

### Expanded macros

Verification uses the checked body of an [expanded macro](language-spec.md#explicit-expression-splices).
Both template forms support value expressions and immutable local bindings.
The same arithmetic safety obligations apply to every executed statement,
even if the macro discards its value. An unused argument does not appear in
the expanded code.

```monkey
macro twice(x) quote { let x = 2; x * unquote(x) }
fn fits(x: i64) { x >= -4611686018427387904 && x <= 4611686018427387903 }
fn same(x: i64) { twice(x) == x + x }
```

Save this as `double.mk`. Run
`monkey verify --function same --prove --requires fits double.mk` to prove
the equality where the result fits in i64. Omitting `--requires fits`
exposes overflow. Effects, control transfers, and bindings exported from
a macro for use by later code are outside this subset.

## Induction and termination

The Go API `verify.BuildInduction` uses the same successful type analysis,
contract selection and `verify.Solve` as ordinary verification. Leave both
unfolding bounds zero. Supply proof functions as ordinary Monkey code;
the verifier does not infer them or change program execution.

```monkey
fn count(n: i64) -> i64 requires { n >= 0 } ensures(r) { r == n } {
    let mut i = 0
    while i < n { i += 1; }
    i
}
fn bounds(n: i64, i: i64) { i >= 0 && i <= n }
fn left(n: i64, i: i64) { n - i }
```

```go
checked := engine.AnalyzeTypes("count.mk", source)
q, err := verify.BuildInduction(checked, verify.Options{Function: "count"},
    verify.Induction{Invariant: "bounds", Decreases: "left"})
if err != nil { return err }
result, err := verify.Solve(ctx, q) // require err == nil and result.Status == verify.Verified
```

The Bool invariant and integer measure take the target parameters followed
by all mutable prefix locals in declaration order. Initialization must be
safe and establish the invariant. The verifier then replaces **every** such
cell with a fresh value of its declared width. At any head satisfying the
invariant, the guard and nonnegative measure must be safe. A true guard
requires a safe body, preservation of the invariant and a strictly smaller
nonnegative measure. A false guard requires a safe suffix and the target's
postcondition. This proves `count` for all nonnegative i64 inputs. Changing
`i += 1` to `i += 0` fails strict decrease.

For direct recursion, omit `Invariant` and supply a measure of the target
parameters alone. Use `verify.Options{Function: "copyN"}` and
`verify.Induction{Decreases: "size"}` for this separate example:

```monkey
fn copyN(n: u64) -> u64 ensures(r) { r == n } {
    if n == 0 { 0 } else { 1 + copyN(n - 1) }
}
fn size(n: u64) { n }
```

The measure must be safe and nonnegative throughout the precondition.
Every executed self-call must have safe arguments, meet the precondition
and strictly decrease the measure. Only for such smaller inputs may the
proof assume that a fresh result satisfies the postcondition (including
`Prove`). The body must be safe and establish the postcondition for every
result so allowed. This checks the base case too. The example verifies for
all u64 inputs; `copyN(n)` instead of `copyN(n - 1)` fails termination.

- Targets have immutable eager integer or Bool parameters and integer or Bool
  results. Loop induction handles a `let` prefix, one top-level plain `while`
  with integer or Bool cells, then a value-producing suffix. No nested loops,
  `break`, `continue` or early returns in this form. Recursive induction does
  not cover mutual recursion, loops or structural recursion on data. Proof
  functions and other callees must translate without loops or recursion.
- Only UNSAT proves the obligations. A SAT model can include an unreachable
  `head.*` state or a `call.*` value permitted by a weak contract. It need
  not replay as a concrete execution. Empty preconditions are still vacuous.
  Termination is in the checked semantics, not a guarantee of stack space,
  memory or a time budget on a particular engine.
- Run `MONKEY_REQUIRE_Z3=1 go test -count=1 ./src/verify -run TestInduction`
  for both proofs, failed 32-step unfoldings and falsification cases.

## Bounded recursion

SMT verification rejects recursion by default. Opt in with `--max-recursion-depth N`
(1–32 active frames per function, counting the initial invocation).

```monkey
fn allowed(n: u8) { n <= 3 }
fn countdown(n: u8) -> u8 {
    if n == 0 { 0 } else { countdown(n - 1) }
}
fn zero(n: u8, result: u8) { result == 0 }
```

```sh
./monkey verify --function countdown --requires allowed --ensures zero --max-recursion-depth 4 program.mk
```

A reachable cutoff is a failed safety obligation. UNSAT therefore establishes
both the property and absence of a cutoff for the selected inputs; SAT may
indicate that more unfolding is needed, rather than a real runtime error.
This is not induction or a general termination prover. The existing expression
expansion budget still applies, and no unsupported operation is silently
ignored. Contract calls are subject to the same bound.

## Bounded loops and local state

Use `--max-loop-iterations N` (1–32 per loop invocation) to enable
`while` with a pure Bool condition, `while let` with a pure subject and
a supported match pattern, and `for ... in range(...)` over the resolved
builtin with one to three i64 arguments. A successful `while let` test
at the cutoff fails the proof. A mismatch skips body obligations while
retaining the subject's safety obligation. [Conditional binding](pattern-matching.md#conditional-binding)
with `if let` inherits the expression match restrictions, including the
restriction on state updates inside match arms. Range arguments are
computed once; signed steps and runtime zero-step errors are modeled.
Local `let mut` value bindings and assignment statements (`=`,
integer `+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`, `^=`, `<<=`, `>>=`) are enabled in the function and loop bodies.
Array, Matrix, Tensor and Struct paths rebuild their containers inside-out, retaining
copied values, with bounds and integer-overflow safety checks. Array iteration
captures a snapshot of the iterable, with the same cutoff obligation as range.
Only existing local value cells may be updated. Nested loops consume the
same global expansion budget. Statement-level if branches can update existing local cells and merge
their state under the condition. Nested expression branches, conditions and
arguments cannot mutate caller state. Unlabeled break and continue are
supported as statements, including inside statement-level if branches.
Labeled break/continue and statement-level early return are supported as
described below. Other iterables, captured state and external effects
remain rejected.

```monkey
fn allowed(n: i64) { n >= 0 && n <= 4 }
fn total(n: i64) -> i64 {
    let mut sum = 0
    for i in range(n) { sum += i; }
    sum
}
fn correct(n: i64, result: i64) { result == n*(n-1)/2 }
```

```sh
./monkey verify --function total --requires allowed --ensures correct --max-loop-iterations 4 program.mk
```

After unfolding, the encoder checks the next loop condition rather than
assuming the loop has finished. A reachable cutoff fails the proof; SAT
may mean insufficient unfolding. This is not an invariant-based proof of
arbitrary loops. No source code is evaluated by the verifier.

## Closed product and sum values

Struct, Tuple and Enum values with supported fields/payloads are represented
by query-local SMT algebraic datatypes. Layout names are generated from exact
checked nominal identities, not source spelling. Inputs are constrained
recursively to valid fixed-width and finite numeric payloads. Constructors
evaluate initializers in source order; structural equality recursively uses
Monkey numeric equality (including equality of signed floating zero).

Supported operations include record construction and field access, tuple
literals, constant and dynamic tuple indices, enum construction, and pure
match arms over enum/tuple patterns (including bindings, wildcards and
supported scalar literals). Branches, calls and contracts can pass or return
these closed values. Method calls need a [known implementation](#checked-methods-and-modules).
Open type parameters and unsupported syntax produce diagnostics. Aggregate queries use ALL; solver unknown/timeouts remain non-proofs.

## Array, Matrix, Tensor, Option and direct indexing

Arrays use SMT sequences with their actual length, rather than a finite
prefix of the input. Symbolic input lengths are constrained to i64 range
and every in-bounds payload is constrained recursively (quantified SMT).
Matrix layouts carry nonnegative row/column dimensions and row-major sequence
data with length equal to their product. No input length cap is assumed.
Solver unknown/timeout is not a proof.

Literals, Array len/push/rest/first/last/get/reverse, Matrix shape/get, and direct
single Array or two-coordinate Matrix reads are supported. Negative indices
count from the end. Direct reads produce the checked T | None; get returns
Option&lt;T> and eagerly evaluates both Matrix coordinates, whereas a direct
Matrix read skips the column on an absent row. Some/None construction,
matching, isSome and unwrapOr preserve present vs absent tags. Closed unions and stored Option values are supported by the tagged
encoding below. HashMap support is described below. Equality of floating payload
sequences uses element-wise fp.eq (signed zero); other arrays use exact
sequence equality.

`reverse()` preserves length and copies the element at `length - 1 - i`
into each in-bounds slot `i`, even for symbolic lengths.
[Array `map` and `filter`](verification-array-transform.md) also support
symbolic lengths with checked callbacks. Array `sort` is not modeled.

Bracket slices on Array and String and two-axis Matrix slices accept
omitted and symbolic i64 endpoints. Each axis clips independently to
`[0, length]` after resolving negative endpoints from the end. Reversed
intervals are empty. For `m[r0:r1, c0:c1]`, a recursive SMT function copies
the selected interval from each logical row, retaining both dimensions
even if one is zero. A known input shape and literal or omitted endpoints
can supply a known output shape for later dense operations. These rules
are separate from `sliceAxis` below.

An indexed receiver such as `a[i][lo:hi]` requires a safe lookup. A miss
returns `None` and skips **all** bounds. A hit evaluates them in order,
even for an empty result. For example, `[[1]][2][1/0:] == none()` verifies,
whereas changing `2` to `0` exposes division by zero. Stored Option values
are not unwrapped. Indexed slices in the strict `?` propagation context
remain unsupported.

Tensor layouts store the shape and logical row-major data as two sequences.
Rank is the shape length. A fixed rank adds an equality constraint. A
recursive volume function checks all dimensions and the exact product
in mathematical integers, including zero axes and scalar shape [] with
volume one. The element validity predicate checks the entire data sequence.
A solver timeout or unknown result leaves the property unresolved.

Rank, size, shape, flatten, zeros, narrow, checked rank widening (including
tagged payloads), reshape, get and direct reads support dynamic rank.
Zeros enforces the runtime allocation limit. Reshape keeps element order
and returns the exact error payload for invalid dimensions or size.
A direct read checks rank before evaluating coordinates and skips the
remaining coordinates on the first miss. Get evaluates every argument.
The existing bounded stateful verification mode also models snapshot
updates and includes rank and bounds failures in its safety obligations.

### Operations with known shapes

Array and Matrix literals may contain symbolic elements. Literal shapes
passed to zeros and successful reshape/broadcastTo calls also make their
dimensions known. For these inputs the verifier expands transpose,
sliceAxis, Matrix.toArray, map with an eager function literal, axis
sum/min/max, add/sub/mul/div and matmul into logical element operations.
It handles vector products, explicit batches, zero inner dimensions and
empty reduction axes. The SMT query checks every multiplication and
addition in the same order as the scalar implementation. In particular,
a final sum in range cannot erase an earlier overflow.

```monkey
fn identity(x:i64) {
    let m = [x,2;3,4]
    m.matmul([1,0;0,1]).unwrapOr([0;]) == m
}
```

This expansion requires literal axes, bounds and permutations and shares
the query budget with calls and control flow. Excessive expansion and
unsupported captures produce a verification diagnostic. See also the
[symbolic cases](verification-opaque.md) for transposes, literal broadcast
targets, leading-axis slices, elementwise arithmetic with one known shape
and empty maps. The verifier never
truncates a view or contraction. Invalid axes are safety failures.
Recoverable shape errors keep the runtime Result payload, and unwrapOr
evaluates its fallback even when the result is known to be Ok.

## Concrete generic calls

The selected verification function remains monomorphic. Its checked direct calls
to top-level generic functions may use inferred or explicit type arguments.
The encoder specializes the checked body using the call's concrete signature,
with separate substitutions at each call. Only supported concrete types and
operations are admitted. A constrained method call needs a concrete
checked witness. A proof covers the reachable specializations, not every
possible instantiation of a generic function.

Direct calls to local associated functions use the checked declaration
and owner type arguments. The verifier expands checked constants, including
generic associated constants, in their declaration scope. A direct numeric
`parse` on a string literal contributes the corresponding `Result`, including
invalid syntax and overflow. A symbolic input to `parse` or an unavailable
body remains a diagnostic. An [opaque callback](verification-opaque.md)
cannot be assumed safe from its signature.

## Local value effects

Mutable local value updates in bounded loops and statement-level conditionals
use the explicit loop/state option. Captured mutable state and external I/O
remain unsupported. The former public `Ref` operations, their heap model
and the dedicated verifier flag have been removed. See [shared state](ref-types.md).

## Result values

Result uses distinct Ok and Err constructors, with uninhabited Never payloads excluded by validity constraints. Constructors, matching, isOk, errorValue, eager unwrapOr, and compatible tagged widening/refinement are supported. An Err is an ordinary value, not a verifier failure. See [Option and Result callbacks](verification-tagged-calls.md) for `map`, `mapErr`, `andThen` and `orElse`.

## Checked failure propagation

Within a function with a known Option or Result return type, postfix ? in
an immutable initializer, ordinary expression statement, or final value
return can extract a success payload or return the enclosing failure tag.
Strict expression trees (arithmetic, constructors, eager direct calls,
record/tuple/array literals, single-coordinate reads) preserve evaluation
order, including diagnostics before a failed operand and skipping the
remaining computation after it. Calls have independent return boundaries.
Later statements, including bounded loops,
are guarded by the remaining normal path. Err/None are not runtime errors.
This slice deliberately rejects propagation in a short-circuit/conditional/
match/loop body, multi-coordinate read, assignment, mutable initializer,
and other unsupported contexts. Such contexts
are rejected even when unreachable, rather than assumed safe.

## HashMap values

HashMap with a single fixed-width integer, Bool or String key type and supported
payload type normally uses an SMT array of explicit Option entries.
[Recursive storage](#recursive-nominal-layout-boundary) uses finite datatypes
for cycles. An absent entry differs from a present None payload. All out-of-domain
integer keys are constrained to absence, and every present payload obeys
its recursively checked type constraints. The same-width keys follow
interpreter hash identity, not a positional index. Symbolic maps use their
whole key domain, not a fixed prefix; the representation may
include maps larger than practical memory, a conservative overapproximation.

Literals, equality, direct lookup, `get`, `contains`, `remove`, `merge`
and mutable local value-path updates are supported. Membership tests the
outer tag. Removal stores absence at the selected key. A merge selects
the right entry wherever it is present, including a stored `None`.
A final plain assignment can insert a missing key;
compound and intermediate updates require existing keys. Old snapshots
remain unchanged. Literal key/value pairs use sequential stores in source order, including
last-writer-wins on duplicate (possibly symbolic) keys. The supported
literal expressions are pure.

For Bool keys (including a single defined Bool type), `len()`, `keys()`,
`values()` and `entries()` inspect both possible keys, false before true.
An absent slot is omitted; a present `None` still contributes one entry.
For integer and String keys, these four methods require a complete set
of possible keys, as described in [ordered map views](verification-map-views.md).
Map iteration and union key types remain unsupported. Queries using quantifiers
can time out; unknown is never a successful proof.

## Closed unions

A union stores one of its checked closed alternatives. The representation
is an SMT datatype; its internal constructor tag is not a new observable
Monkey type. Widening re-encodes the actual member, including compatible
Option/Result payload widening. Narrowed reads carry safety obligations
instead of silently assuming membership. Pattern matching selects by
runtime tag/literal/shape and source order, and joins the binders from
matching alternatives. Raw Array/HashMap/Matrix lookup flattens its absent
alternative into the checked result union, while get preserves the outer
Option (including Some(None)).

Equality compares actual values, including exact cross-width numeric
comparison, signed zeros, None versus absent Option, and compatible
collection shapes. It does not compare internal union constructor IDs.
Array/Map comparisons recursively use semantic equality when payloads
contain unions. Distinct nominal identities stay distinct. Generic calls
can specialize to supported closed union descriptors. Union-receiver
method dispatch, arbitrary open types, widening invariant collection
representations and unsupported effects remain rejected. String equality
uses the same byte sequences as [defined values](#defined-values).

## Bounded loop control

A break exits its nearest loop, and continue skips the remaining body
while retaining earlier local value updates. Nested loops consume
their own signals. Branches with a control signal are translated as
statement-level if; unsupported expression-level exits are rejected.
The encoder guards each later statement's effects and safety by the normal
continuation. The next-iteration cutoff is checked only on paths that
have not broken out, including paths that continued. This is still bounded
unfolding, not an invariant proof. Labels use resolved loop identity, not matching source spelling. A jump
to an enclosing loop propagates through intervening loops, retaining prior
writes, and is consumed only by its target. Return is consumed only at the
function boundary.

## Tuple and nested positional reads

Tuple literals retain their exact position types. Computed i64 indices
select a runtime field and widen to the checked union, with negative
positions and out-of-range None. Tuple get keeps an explicit outer Option.
Multi-coordinate reads over supported Array, String, Tuple and HashMap values
unwrap only the lookup's outer Option before proceeding; a nested Matrix
consumes its final two coordinates. A nested Tensor consumes its remaining
coordinates according to runtime rank. Absent intermediate slots skip all
later coordinates, including their runtime error obligations. A statically
absent tuple position skips coordinates the checker has not annotated.
Stored Option payloads are not implicitly unwrapped. Unsupported receiver
types and propagation in multi-coordinate expressions remain rejected.

## Structured exits and early returns

A function can return early from a statement or statement-level if, while,
range or Array loop. An explicit return value (including a bare Unit
return) is distinguished from normal fallthrough and recoverable failure.
The function joins the returned value with the final normal value under
its checked result descriptor. Each branch and iteration guards subsequent
state, safety and cutoff obligations. Nested calls have independent return
and loop targets. Local updates preceding an exit are preserved.

This slice does not admit control transfer inside arbitrary nested
expressions, effectful match arms or combinations of early return and
postfix failure propagation. Existing strict-expression propagation and
final value returns remain supported. No invariant or unbounded proof
is implied.

### Defined values

Closed independent types whose base has a supported SMT representation
(including integer, Bool, String, f32/f64 and supported composite values) retain
their nominal source identity while reusing the base's SMT sort. Explicit
immediate-base wrapping and unwrapping preserve the checked value; tagged
and union widening uses the ordinary checked encoding. Defined integer
and float arithmetic retains nominal results, checked overflow and IEEE
rounding. Equality requires the same nominal identity and uses the
payload's semantic equality, including floating signed zeros in arrays.
Integer, Bool and String keys retain their nominal identity in HashMap.
Different nominal key types occupy disjoint domains even when their SMT
sorts coincide. String literals, concatenation and equality use sequences
of bytes so all UTF-8 characters survive translation. Each literal byte
counts against the expression expansion budget.

Callable, Range and Iterator parameters can be compared by identity and
wrapped or unwrapped. An identity token carries no information about a
function's result, captured state or effects. A call through an unknown
parameter still produces an unsupported-call diagnostic.

### String operations

`contains`, `startsWith` and `endsWith` compare exact bytes, including on
symbolic inputs. There is no Unicode normalization. `len()`, `get(i)`,
`[i]`, `split("")` and direct bracket slices use UTF-8 decoding units, not
bytes or grapheme clusters. The SMT decoder consumes a valid one- to
four-byte encoding or a single invalid byte at each step. Lookups and
empty-separator splits preserve the original bytes. Slices re-encode
invalid units as U+FFFD, matching the runtime's conversion through runes.
Negative indices and missing values follow the Array lookup rules.

```monkey
fn sameUnit(s:String, i:i64) { s.get(i) == s.split("").get(i) }
fn example() { "é猿💠"[-2:] == "猿💠" && "💠".len() == 1 }
```

`split`, `replace` and `trim` also accept symbolic text. The SMT search
consumes each nonempty match in full, otherwise advancing one byte. Splits
retain empty fields. Replacement never searches inserted text. An empty
search pattern inserts the replacement before, between and after decoding
units. Trimming uses Go's Unicode White_Space table and preserves interior
bytes. For known operands the encoder can use the same Go operations as the
runtime, charging emitted bytes and fields against the expansion budget.

`upper` and `lower` use the Go toolchain's simple Unicode mappings, not
locale-specific rules or multi-rune expansions. The symbolic encoder
searches `unicode.CaseRanges` and re-encodes each mapped rune as UTF-8.
Each invalid input byte becomes one U+FFFD. The byte length may change,
but the rune count cannot: `len()` can reuse the input count even across
a chain of case conversions. Lookups and byte comparisons use the mapped
text. Both directions share one table per query, charged once per range
against the expansion budget. Known inputs still use Go directly.

```monkey
fn sameLength(s:String) { s.upper().lower().len() == s.len() }
fn simpleCase(s:String) { s != "ßK" || s.lower() == "ßk" }
```

For integer parsing and formatting in Array conversion callbacks, see
[Array transforms](verification-array-transform.md#callbacks). Direct symbolic
numeric parsing and formatting remain unsupported.

The decoder exposes a one-byte base case so Z3 4.13.3 can produce a
counterexample to `s.len() == 0` without unfolding a symbolic sequence.
The search uses byte prefixes rather than relying on solver support for
`seq.indexof` on byte sequences. Neither optimization bounds the input.
Proofs requiring induction over arbitrary text or matrix windows can still
return unknown or time out; neither result is a proof. For example, with
Go 1.27.5 (Unicode 17.0, 336 case ranges), Z3 4.13.3 and 5.5.0 both found
one-byte counterexamples to `s.upper() == s` but neither settled
`s.upper().upper() == s.upper()` within 10 seconds.

### Recursive nominal layout boundary

Direct and mutual recursion through products and sums use a single group
of SMT datatypes per cycle, including closed generic instances. Recursive
predicates check the validity and equality of field values at every depth.
The equality encoding preserves IEEE signed-zero equality.

Cycles may pass through Array, Matrix, Tensor and supported HashMap
storage. For example, `fn f(t:Tree){t==t}` verifies with any one of
`Matrix<Tree>`, `Tensor<Tree>`, `HashMap<String, Tree>` or `HashMap<i64, Tree>` as the type of
`children` in `struct Tree { children: ... }`.

* Within a cycle, an Array is a finite list and a Bool map is a pair of
  optional entries. Constructors and field reads convert between these
  representations and the ordinary SMT sequences and maps. Matrix and
  Tensor reuse the list for row-major data. The usual dimension, rank,
  volume and i64 length checks apply at every depth, including zero axes
  and the one-element rank-zero case.
* An integer or String map in a cycle stays a finite list of present
  entries. An arbitrary SMT array over String keys need not have finite
  support, so it cannot serve as the source of a total packing function.
  Each list has strictly increasing keys (numeric or bytewise), with
  integer bounds checked throughout. This gives every finite map a unique
  key order without sampling keys or bounding depth. Writes replace equal
  keys, removal drops the entry, and merge writes the right map's entries
  into the left. Equality compares the ordered keys and **semantic**
  payloads, not insertion order or float bit patterns.

Representability does not guarantee that Z3 can settle a query. For
`struct Tree { children: HashMap<String, Tree> }`, the claim
`fn f(x:Tree){x.children.get("猿")==none()}` is false: try
`f(Tree{children:{"猿":Tree{children:{}}}})`. Z3 4.13.3 and 5.5.0 timed
out at 10 seconds on this symbolic input. Neither result is a proof.

Cross-width map equality compares membership and payloads at **every**
mathematical integer key, using list lookup or SMT selection as appropriate.
For example, `HashMap<i64, Tree>` and `HashMap<u8, Tree>` can agree at 255, but a present
key 256 in the former has no counterpart in the latter.

A recursive union's tag selects a layout, not a runtime identity. For
`struct Tree { children: Array<Tree> | Array<i64> }`, the two empty arrays compare
equal, but a `Tree` element never equals an integer. The verifier compares
list and sequence heads recursively and requires both tails to end together.
Matrix and Tensor comparisons also require the same shape, even at zero
volume: a `0 × 3` matrix differs from a `3 × 0` matrix.

For `HashMap<Bool, Tree> | HashMap<String, Tree>`, the key identities are disjoint, so
only two empty maps agree across alternatives. With compatible keys the
verifier compares both Bool slots, or walks the complete ordered list,
checking each lookup and removing its key from the other map. The remainder
must be empty. Membership and stored payload are separate: a stored `None`
is not a missing key. These checks use no collection or recursion bound.

Solver versions can differ on symbolic comparisons. For
`struct Tree { children: Array<Tree> | Array<u8> }`, the claim
`fn f(x:Tree){x.children!=[0,255]}` is false: try
`let y:Array<u8>=[0,255]; f(Tree{children:y})`. Z3 5.5.0 found a counterexample;
Z3 4.13.3 timed out at 10 seconds. Both proved `x.children!=[0,256]`.

For these recursive integer and String maps, `keys()`, `values()`,
`entries()` and `len()` traverse the complete list. The empty constructor
contributes no items. Each node contributes exactly one key and its stored
payload, including a stored `None`, before all larger keys. The validity
rule uses [runtime key order](hashmap-order.md), so replacement changes the
payload but not rank or multiplicity. This does not require an upper bound
on the number of entries or on nesting depth.

This models finite values, not termination of functions traversing them.
Function recursion still requires an explicit bound. A reachable cutoff
fails verification, and a timeout or unknown result never proves a claim.

Pure Bool match guards use ordered conditional selection: an unsuccessful pattern skips its guard; a false guard continues; a failing guard on a matched pattern fails safety rather than falling through. Named Struct selectors and immutable destructuring are available for supported layouts. Effectful guard state changes and control transfers outside the supported expression subset remain diagnostics.

### Checked methods and modules

[Embedded modules](standard-library.md#embedded-monkey-modules) need no
file grant. The `std:bytes` byte-order functions use ordinary Monkey
arithmetic. The verifier can prove `b.readU32LE(b.u32LE(x)) == some(x)`
for every `u32` and likewise for big-endian order.

The [time module](standard-library.md#dates-and-times) implements arithmetic
in Monkey. The verifier checks whether adding a signed duration stays in
range for all pairs of `i64` inputs. It also proves that adding the
difference between any two valid instants to the first recovers the second.
Private Go primitives for calendar conversion, regular expressions, math,
text encoding, checksums and data formats have no SMT model.

A direct call to a local nominal method (including a method defined in an
explicit impl) may be verified using its exact checked binding. Generic
receiver and method-local binders must specialize to concrete types. The
receiver is evaluated once before eager arguments; the same safety and
recursion checks used for direct functions apply. Concrete constrained calls can additionally expand the exact local method
identified by a checked conformance witness. The verifier does not infer
implementations from method names. Missing or ambiguous witnesses,
mutable parameters, unsupported captures and unsupported layouts produce
diagnostics. Selecting a [bound method value](user-methods.md#bound-method-values)
creates a closure and is outside the verifier's first-order subset.
Use a direct method call when the receiver and implementation are known.

`verify --module-root DIR --function f --prove FILE` grants reads of
module source under DIR. Verification uses the same checked module
snapshots as the compiler and never runs initializers. The proof assumes
the immutable root imports and declarations have completed. It covers
direct exported functions and constants, associated members, methods
and constrained calls, including when the caller supplies the concrete
witness for a generic defined by a dependency. Calls that would load a
module inside the target function remain unsupported.

The verifier rejects calls through built-in interface implementations and
packing a built-in receiver into `dyn`. This restriction leaves the existing
support for direct collection operations unchanged.

For internal `dyn` values the verifier encodes a tagged choice of concrete
payloads from checked nominal conformance witnesses. It evaluates the receiver
and arguments once and tests the safety obligation of the selected
method. An external `dyn` parameter, including one nested in a record or
array, can have implementations beyond the checked program. The verifier
models [open inputs](verification-opaque.md) without assuming a closed set
of callers. A reachable dispatch on such an input fails verification.
