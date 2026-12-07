# Monkey language — normative interpreter baseline

Status: reference behavior through M3 standard input, Result chaining and module
loading (#208, #209, #210), Unit (#250), explicit mutable bindings (#251), labeled loops (#277), and structural value equality (#260). This specification is a versioned
baseline, not a static type-system design. Normative requirements below are
shared by the interpreter and future VM/JIT; examples are illustrative. Changes
to these requirements MUST update the conformance fixtures and relevant unit
tests in the same PR. See [conformance](https://github.com/smirror/monkey-go/blob/main/src/conformance/cases.json).

## 1. Source, tokens and syntax

Source spans preserve the original source snapshot. A span is a half-open range
with zero-based UTF-8 byte offsets, one-based lines and rune columns. CRLF is a
single line break; lone CR and LF also start a line. Tabs count as one column.
Malformed tokens, incomplete strings/comments and parser errors are syntax
diagnostics, and a submission with any syntax diagnostics MUST NOT evaluate.

Identifiers start with an ASCII letter or underscore; subsequent characters may
also be ASCII digits (#253).
Reserved words are fn, macro, let, true, false, if, else, return, for, in, while,
break, continue and match. lazy, ident and mut are contextual modifiers/annotations, not
reserved globally. null is an ordinary identifier, not a literal. The
empty parenthesized expression () is the Unit literal, including whitespace
or comments between delimiters. It is not an empty tuple.

Line comments begin with // and terminate at a newline. Nested block comments
begin with /* and end with */. Comment syntax inside a string is literal; string
syntax inside a block comment has no effect. Double-quoted strings decode
backslash-n, backslash-t, backslash-r, escaped backslash and escaped double
quote. Unknown escapes are syntax errors. Raw newlines are accepted.

Integer tokens contain ASCII digits, interpreted by the current parser as
signed int64 via Go base-0 parsing: leading zero denotes octal (010 is 8, 08 is
invalid). This is an explicit compatibility rule, not a recommendation for
future syntax. int("010") instead parses decimal 10. Hex prefixes and digit
separators are not single numeric literal tokens. A negative sign is a unary
operator; MinInt64 can be expressed as (-9223372036854775807 - 1).

Float tokens use digits, optional fractional part with digits on both sides of
the dot, and/or exponent e/E with optional sign and mandatory digits. They
are decimal. Overflowing or invalid literals are syntax diagnostics.

The only for syntax is '[label:] for [mut] name in expression { statements }'. A
while loop may also have a label. while takes an
ordinary expression, optionally parenthesized. if requires a parenthesized
condition, with a block and optional else block. Function parameters are
comma-separated identifiers, optionally prefixed with lazy, mut, or lazy mut
(in that order for a mutable by-name parameter). Function and macro
bodies use braces. Array and hash literals use brackets and braces respectively.
A comma inside parentheses constructs a fixed tuple, such as (1, "text")
or (1,). Empty parentheses remain Unit. Destructure a tuple with
let (x, y) = value, or let mut (x, y) for mutable leaves. All names are
installed after the complete initializer and pattern succeed. See
[tuple types](tuple-types.md).
Statements may have trailing semicolons; break/continue without semicolons
require a newline, closing brace or EOF. This is not an exhaustive grammar;
parser recovery messages and malformed-source edge cases are covered by the
parser tests.

### Type annotation syntax (#253)

A let or let mut binder may be followed by colon and a type expression.
Function parameters (including lazy/mut) may have the same annotation;
a function may specify its result after ->. The separate type grammar is:

```text
type       = atom { "|" atom }
atom       = name [ "[" type { "," type } "]" ]
           | "(" [ type ] ")"
           | "fn" [ "[" name { "," name } "]" ] "(" [ parameter { "," parameter } ] ")" "->" type
parameter  = [ "lazy" ] type
```

Examples: i64, Array[Option[i64]], i64 | None, fn(lazy i64) -> String,
(fn(i64) -> i64) | None. Empty parentheses denote Unit; `Tuple[T, U]` describes a fixed-length
positional value. A singleton tuple uses `(x,)`.
A function result consumes a full type expression. Square brackets introduce
type arguments in annotation contexts and distinct type parameter names after
the fn keyword, as in `fn[T](x: T) -> T { x }`. Ordinary indexing/array literals
retain their meaning. Explicit type argument calls use `f[T](x)`; lexical
resolution distinguishes known callable bindings from ordinary value indexing.
Quantified callable types such as `fn[T](T) -> T` may occur in annotations.
See [explicit generic declarations](explicit-generics.md). Angle-bracket type arguments are not
accepted; ordinary >=, ||, and comparison expressions keep their meaning.
Type names are not value identifiers; macro identifier parameters do not
substitute type names. Macro parameter : ident remains a syntax annotation,
not a type. All type syntax nodes retain source positions and are copied
during AST rewrites and macro expansion.

The parser records syntax without resolving names, validating constructor
arity, or inferring types. The current unchecked evaluator explicitly
rejects annotated declarations or function literals when evaluated, before
initializing a binding or creating the function. Opt-in typed execution
checks and lowers the source before evaluating. Plain check still parses
and expands only; check --types adds semantic and type analysis.
See [static type model](static-type-model.md).

### Tagged match expressions

A match evaluates its subject once and tries comma-separated arms in source
order. Each arm is pattern => expression or pattern => { statements }.
Patterns are Some(p), None, Ok(p), Err(p), _, or an immutable identifier
binding. Tag patterns can nest. Every arm has its own lexical scope.
A matching arm contributes its normal value to the match expression;
return, loop control and diagnostics propagate. The unchecked interpreter
reports an unmatched subject as a runtime diagnostic. Static analysis
rejects non-exhaustive and unreachable/incompatible tagged arms before
execution. Scalar literal patterns use existing exact equality. Bool and Unit
have finite coverage; open numeric and string domains need a wildcard or
binding for the remaining values. Tuple patterns have fixed arity and recursively match positional elements.
Guards remain a separate extension.
See [pattern matching](pattern-matching.md).

## 2. Evaluation and operators

The runtime is dynamically typed. A mutable binding may still change its value's
type; static type enforcement is a separate future stage.
Expressions normally evaluate once, left to right; logical short circuit,
lazy parameters, and macro expansion are explicit exceptions. Array elements
and ordinary call arguments are evaluated in source order. Hash literal pairs
have unspecified evaluation order because the current AST uses a map; programs
MUST NOT rely on pair evaluation order or duplicate-key resolution.

Precedence, highest first:

| Level | Syntax | Associativity |
|---|---|---|
| Subscript | a[i], a[i, j] | Left |
| Call | f(args) | Left |
| Prefix | !, unary - | Prefix |
| Multiplicative | *, /, % | Left |
| Additive | +, - | Left |
| Ordered comparison | <, <=, >, >= | Left |
| Equality | ==, != | Left |
| Logical AND | && | Left |
| Logical OR | logical OR (two vertical bars) | Left |
| Assignment | =, +=, -=, *=, /= | Right |

Parentheses override grouping. Ordered comparisons are binary, not mathematical
comparison chains. && and logical OR return Boolean results and do not evaluate
an unnecessary right operand. ! returns the negation of truthiness.

Integer is signed 64-bit. Arithmetic is checked: addition, subtraction,
multiplication, division and negation overflow, division by zero, and remainder
by zero are terminating runtime diagnostics. Integer division truncates toward
zero; a nonzero remainder has the dividend's sign. MinInt64 % -1 is zero.

Float is finite IEEE 754 binary64, with nearest-even rounding. Mixed Integer/
Float arithmetic promotes Integer to Float (which may lose precision). Float
and mixed numeric comparisons compare represented values exactly, not via
rounded integer promotion. +0.0 and -0.0 compare equal; non-finite results
and division by signed zero are diagnostics. Subnormal values and signed-zero
underflow are allowed. % takes Integer operands only. + concatenates two
Strings; other ordered or arithmetic String operators are not defined.

Equality: numbers compare numeric values (including mixed numeric types);
Booleans and Strings compare contents; no normalization or case folding;
different nonnumeric types compare unequal. Arrays and tuples compare elements in order, within the same value kind;
HashMaps compare the same key set and recursively equal associated values,
regardless of insertion or iteration order. Options and Results compare tags
and recursively equal payloads. Functions, builtins and Range retain identity;
closure state is not traversed. != negates ==. No implicit unwrapping of
Option or Result. Hashability is unchanged (Integer, Boolean, String only).
Host-injected cyclic containers are compared by visited object pairs; they do
not cause unbounded traversal. Host objects must be valid and not mutated
concurrently during equality. Non-finite numeric payload comparisons diagnose
as before. Array/HashMap operations are non-destructive: assignments and
argument passing may share storage, but normal Monkey operations cannot
mutate another binding's collection. Explicit nested updates (#261) must
preserve value independence; COW/packed layouts (#272) remain optimizations.

## 3. Bindings, scopes and control flow

let declares an immutable binding; let mut declares a mutable binding. Both
evaluate their initializer and return its value. Every declaration creates a
fresh cell even when the name already exists in the same scope. Initializers
see the preceding bindings, except a directly declared function literal
captures its own new binding for recursion. A name resolves to the nearest
lexical binding, then builtins. Ordinary declarations may shadow builtins.
mut is contextual: let mut = 1 declares a variable named mut. Immutability
protects the binding, not arbitrary mutation of host-owned objects; it does
not mean compile-time constant evaluation.

Assignment and compound assignment require an existing mutable binding (or a subscript rooted in one).
They resolve and validate its cell before evaluating the right side (or
forcing a lazy parameter). Assignment evaluates the right side once and
returns the stored value. Compound assignment additionally captures the old
value once and applies the corresponding binary operator. A later shadowing
declaration cannot redirect the store. Failure or a control-flow exit
prevents the store but does not roll back earlier side effects. The %= operator
is not supported. The Go host's Set/SetSymbol declare new
mutable cells for compatibility; DeclareSymbol explicitly chooses mutability.
Resolved Binding.Set and Reassign cannot modify an immutable cell.

if selects only one branch; a branch block executes in the surrounding scope
(not an implicit new lexical scope). With else, it returns the selected
branch's last evaluated statement. Without else, it discards ordinary body
results and returns Unit on either condition; all control-flow exits still
propagate. false and Unit are falsey; all other ordinary values are truthy,
including zero, empty strings, empty collections, None and Err. Tests of
presence/success use explicit predicates rather than truthiness. The opt-in
static analysis requires Bool for if/while conditions, ! and logical operands;
the compatibility-mode runtime retains existing truthiness.

for evaluates its iterable once in the outer scope, then iterates Array or
Range values. A Range is lazy; range(stop), range(start, stop), and
range(start, stop, step) use integer arguments, default start 0 and step 1,
exclusive stop and a nonzero signed step. Iteration does not wrap at int64
bounds. Each iteration of for creates a fresh child scope and fresh loop
variable (immutable by default; for mut name allows local updates). Each
while condition executes in the outer scope; its body also creates a fresh
child scope per iteration. Assignments to mutable outer bindings remain
visible. Body-local names do not persist into the next iteration. Both loops discard
body results and return Unit on normal completion or break.

Bare break exits the innermost loop and bare continue proceeds to its next
iteration. A loop may have a label (identifier followed by colon before for
or while). break label exits that enclosing loop; continue label proceeds to
its next element (for) or condition evaluation (while). Neither takes a value.
The optional target identifier is on the keyword's line. Labels have a
separate namespace from values and are only visible inside their loop body.
A loop's own condition/iterable is not in its control scope, although an
enclosing loop may be targeted there. Duplicate simultaneously active label
names in source, unknown targets and labels on non-loop statements are syntax
diagnostics; names can be reused in non-overlapping scopes.

The parser binds each explicit control reference to an immutable loop
identity, not a runtime variable. AST copies preserve it. Only the matching
loop consumes a targeted control signal; inner loops propagate it unchanged.
The target loop's normal completion or break yields Unit. Neither bare nor
targeted control may cross a function or deferred-argument boundary; control
inserted by macro expansion that violates this boundary is diagnosed if
evaluated. Return and diagnostics propagate through all loops.

Functions are first-class closures over the lexical bindings visible when
created. Mutable captured cells are shared; later declarations, including
REPL submissions, cannot change their identity or introduce previously
unbound names into that capture. Direct let/let mut function-literal
declarations support self-recursion; general forward references and mutual
recursion without prior mutable bindings are not provided at this stage.
Each call creates a child scope with exact-arity parameters. Parameters are
immutable unless prefixed with mut. Normal arguments are evaluated before
the body; by-name arguments capture the caller's expression and visible
cells at their argument position, evaluate on every read, never memoize,
and do not execute when unused. Declarations during a deferred evaluation
remain in that deferred environment; updates to captured mutable cells are
shared. Assignment to a lazy mut parameter replaces its local binding,
not the caller's expression. A deferred argument has its own
control-flow boundary. An explicit return exits the function; absent return,
the last evaluated statement is its value (empty body yields Unit).
Bare return followed by semicolon, closing brace, or EOF returns Unit.
A newline alone does not terminate return with a following expression.
Top-level return completes the current submission. Trailing semicolons
continue to delimit statements rather than discard their values.

## 4. Macros

Top-level let name = macro(parameters) { ... } definitions are registered
before runtime evaluation and removed from the executable program. Macro
calls are expanded as syntax templates, outside-in, before evaluation; an
unused argument is neither expanded nor executed. Repeated occurrences
execute independently. Parameters marked name: ident accept identifier
syntax and can explicitly substitute binding positions. Other parameters
substitute expressions. Introduced names are hygienic, private to the
expansion; caller argument syntax keeps its context; free template names
resolve at the top-level definition environment. Macro expansion does not
create a function control boundary. Recursive expansion is bounded (32
nested expansions), and invalid arity/identifier arguments produce macro
diagnostics. The runtime session retains macro definitions across submissions.
Introduced loop labels and their control references share a distinct macro
expansion context; inserted caller arguments retain their resolved identities,
so a same-spelled label in a macro cannot capture caller control. Labels are
literal private syntax, not value or ident-parameter substitution sites.
Mutability of introduced declarations and parameter/loop binders survives
expansion. Assignments, including explicit identifier parameters, respect
mutability at the resolved runtime binding. See macro hygiene tests for
shadowing and source-location contracts.
Macro syntax is still experimental; quotation/AST transformation is not
part of this baseline.

## 5. Values and collections

Runtime type names include INTEGER, FLOAT, BOOLEAN, STRING, ARRAY, HASHMAP,
FUNCTION, BUILTIN, RANGE, OPTION, RESULT and UNIT. type(value)
returns a String name, not a static type object.

String length/indexing count UTF-8 decoding units, not grapheme clusters.
Negative Integer indices count from the end (-1 is last). Indexing returns a
one-unit String directly, preserving its bytes. Array indices use the same
negative-index convention and return the actual element. HashMap subscripting
uses hashable Boolean, Integer and String keys; negative integer keys are
ordinary keys. Floats and other values cannot be keys. For all three,
absence returns None, and index type misuse produces a diagnostic.
Stored Options/Results are returned as-is, not automatically unwrapped.
collection.get(index) returns Some(value) or None, distinguishing a present
None from a missing entry. first()/last() likewise return explicit Options.
Unit is a valid present payload, distinct from absence. Legacy Null or nil
payloads in host-created collections trigger a compatibility diagnostic
when retrieved; they are not silently lost.

rest() and push(value) return fresh arrays; [].rest() and [x].rest() return empty arrays.
map, filter, sort, reverse, keys and values are non-mutating, shallow
operations on the input collection. map/filter visit each element once in
input order; filter requires Boolean callback results; map accepts Unit
and explicit Option/Result values, but rejects legacy host Null/nil results.
Callback diagnostics
propagate, without rolling back earlier side effects. Already-evaluated
values are passed even to by-name callback parameters. Known user-function
arity is validated even for empty input. Sort is stable, requires all finite
numbers or all Strings without a comparator, and otherwise accepts a
two-argument Boolean strict-weak-order comparator. Mixed numeric sort uses
exact numeric comparison. String sort is lexicographic byte order. keys
and values share canonical ordering: Boolean (false first), signed Integer,
String (byte lexicographic), in that type order. Hash display/pair evaluation
order is not specified.

## 6. Explicit absence, recoverable failure and diagnostics

Unit has exactly one ordinary value (), with runtime type UNIT. All
Units compare equal, independently of host object identity; Unit is distinct
from every other type, is falsey under the current dynamic rules, is not
hashable, and can be stored, passed, returned and wrapped as a payload.
Option represents presence or absence. some(()) is present and differs from
none(). isSome() tests presence. Result represents Ok or Err with an ordinary
non-null payload (including Unit); ok/err construct those tags.
isOk() tests success; errorValue() returns Some(payload) for Err and None for
Ok. unwrapOr(fallback) accepts either tagged type and returns the present/success
payload or fallback, eagerly evaluating both arguments. Tagged values are not
hashable, and no general implicit extraction or automatic error propagation
is defined. Err is an ordinary language value, not an evaluator diagnostic.
result.andThen(fn) calls a Result-returning callback only on Ok, preserving
Err unchanged. result.orElse(fn) calls one only on Err, preserving Ok.
Arguments are eager, callback bodies conditional; callable type and known
arity are checked even on inactive branches. Callback diagnostics propagate
unchanged. No automatic early return, catch-all try/catch or Go panic capture
is introduced.

Runtime diagnostics stop the current submission and propagate through
functions, loops, operators, macros and builtin callbacks. They carry
kind, message, location and entered user-function/macro call frames ordered
innermost first. Operand errors preserve their original location and stack.
The host distinguishes syntax, macro, runtime and IO diagnostics from values.
Direct calls to module-loading builtins also trace their import call sites.
No Go panic is a language-level failure mechanism. A failed submission does
not roll back earlier executed statements or registered macro definitions.
A parse failure prevents runtime evaluation and macro registration.

Normal source evaluation no longer constructs legacy Null. The deprecated
Go object.Null and evaluator.NULL remain for host API compatibility only;
host-injected Null is outside the language guarantee and is falsey. Empty
submission and internal nil remain distinct from Unit. Static type checking,
exhaustiveness, generic type representations, automatic propagation syntax and
migration of existing recoverable errors are future design work. Direct index success has a value-or-None contract,
not a statically uniform Option[T] result.

## 7. Host capabilities and standard library

A session owns its runtime and macro environments. Separate sessions are
independent; the host serializes calls to the same session. Empty or
comment-only input has no language value (host nil is distinct from Unit).
Source parsing and macro expansion precede evaluation. Plain check performs
only parsing and expansion, and check --types also checks types. Neither
executes user expressions. run --types and repl --types check before execution.
CLI run emits explicit print output, not the last expression; REPL displays
the last value, and reports diagnostics separately. args returns a fresh
array of program arguments, excluding the source filename. print uses the
session's writer and yields Unit; output failure is an IO diagnostic.

int, float and string implement checked explicit scalar conversions as
specified in the README: decimal strings, int64 range, finite binary64,
truncation toward zero, Boolean 0/1, and round-tripping float formatting.
Invalid conversions are currently runtime diagnostics. split/replace/trim/
upper/lower operate on Strings as described in the README (Unicode simple
case mappings, Unicode whitespace, exact non-overlapping replacement and
empty separator splitting into decoding units). Arity and type errors are
diagnostics, not implicit coercions.

read_file and write_file require explicit session-owned rooted file grants.
Read/write are independent; zero grants deny. Only relative localized slash
paths within the trusted root are accepted, UTF-8 regular-file text only,
at most 16 MiB per operation. Read returns Ok(text); write returns Ok(byte
count). Recoverable failures return Err(stable code), never raw OS paths or
error strings. File writes are non-atomic. This capability is not a complete
process sandbox; restrictions and grant flags are documented in README.

input() / input(prompt) uses the session's single shared line reader. It
returns Ok(Some(line)) for a line, including empty lines, Ok(None) at EOF,
and Err(stable code) on read/prompt failure or unavailable input. LF/CRLF
are removed; a final unterminated line is accepted, stripping its final CR.
The scanner buffer limit is 1 MiB. Invalid UTF-8 is Err(invalid_utf8).
Prompt output has no added newline. A nil input capability denies input.
REPL source and program input consume the same stream sequentially, but
only the source collector interprets commands or multiline syntax.

## 8. Module loading

import(path) is an ordinary runtime builtin, not a keyword. It requires an
explicit host-owned module-source capability, independent of file-I/O grants.
Source loading is rooted, relative, UTF-8, regular-file text limited to
16 MiB for the filesystem adapter. Relative .mk paths are normalized from
the importing module's logical directory; the result MUST stay within the
root. Absolute paths, colon, backslash, NUL and invalid UTF-8 are rejected.
The host supplies a logical entry path (root-relative if omitted); Execute's
diagnostic filename MUST NOT grant filesystem access. REPL imports initially
resolve relative to the root.

Modules evaluate with independent runtime and macro environments, but the
same explicitly granted I/O capabilities and original program arguments.
Their returned HashMap is the public namespace, containing only String
keys and non-null ordinary values. Other bindings are private. Exported
closures retain module scope and resolve imports relative to their defining
module, even when called later in another source unit. Missing members
return None, consistent with HashMap indexing. No implicit exports or
dedicated member syntax are provided.

A successful module is initialized exactly once per session per normalized
logical path and its namespace identity is cached. Dependencies are
initialized on demand in evaluation order. Physical aliases (symlink or
hardlink) are not deduplicated. A currently initializing module or the
entry source cannot be imported again; at most 64 module initializations
may be active. Failed loads are not cached; earlier effects and successful
dependencies are retained. The host adapter MUST enforce the root boundary
during filesystem access; it is not a complete process sandbox.

Missing/denied modules, invalid paths, invalid export namespaces, cycles
and source initialization errors terminate the current submission. Imports
are source dependencies rather than general file-read Results. A syntax
or macro failure in an imported module retains its first diagnostic and
source location; runtime failures retain their original source and stack.
Direct import call sites add frames; callback-invoked imports use the
ordinary callback diagnostic contract. check only parses/expands the supplied
source and does not load imports. No package registry, reload mechanism,
static dependency resolution or cross-module macro exports are specified.

## 9. Observable conformance and intentionally unspecified behavior

The engine adapter must return a typed value (or no value), stdout, and
structured diagnostics. Conformance tests compare type and stable Inspect
representation, stdout bytes, diagnostic kinds/messages, source locations and
stack frames. HashMap display ordering, address identity across executions,
timing, allocation, host OS error details and unspecified evaluation order
must not be used as portable conformance expectations. Identity-sensitive
cases compare values within a single submission rather than host addresses.

Known compatibility boundaries: leading-zero integer literal parsing differs
from int(string); if-block scope differs from loop/function scope; Unit
and absence are distinct; hash literal pair order is unspecified.
These are deliberately recorded instead of silently changed by the VM.
Switch/match, static types, and VM/JIT behavior beyond this baseline require
subsequent specification amendments. Current interpreter semantics are not a claim of
static safety. The baseline covers all implemented core semantics, but the
full grammar and host-specific failure mapping still use the implementation
and unit tests as supplementary reference.

### Type alias declarations

`type Name = Type` introduces a top-level type alias in checked source.
It is not a value binding; `type(value)` retains its builtin meaning.
See [type declarations](type-declarations.md).

### Subscripts and indexed value updates

A single pair of brackets contains one or more comma-separated coordinates:
`array[i]`, `matrix[i, j]`, `tensor[i, j, k]`. Consecutive value subscripts
such as `matrix[i][j]` are syntax errors. Nested array literals remain valid;
a single subscript may still retrieve a row from a nested Array. A distinct
rectangular Matrix requires exactly two coordinates.

For reads, the receiver is evaluated once, followed by the coordinates in
order. Each intermediate lookup must be present; absence returns None without
evaluating later coordinates. Stored Option values are not implicitly unwrapped.
The last coordinate uses the ordinary direct-index contract.
Array and HashMap update paths must have a mutable root binding. They
rebuild the changed path, evaluate indices and RHS at most once, and return
the new leaf value. See [value updates](value-updates.md) for failure and map
insertion rules. Range/slice selectors (for example `matrix[0:3, 0:3]`) are
planned for the same bracket syntax, but are not implemented by this change.

### Checked failure propagation

In a checked function with a known Option or Result return type, postfix
`?` extracts the success payload or returns the original failure tag.
It cannot cross a deferred argument boundary or propagate evaluator
diagnostics. See [failure propagation](failure-propagation.md).

### Explicit shared references

`ref(value)`, `cell.read()` and `cell.write(value)` expose shared
cells. A Ref is distinct from a mutable variable binding and compares
by identity. See [shared references](ref-types.md).

### Rectangular matrices

`[1, 2; 3, 4]` constructs a Matrix, distinct from an Array of Arrays.
Each row must have the same nonzero width. `[1, 2;]` is a one-row Matrix;
`[1; 2]` is a one-column Matrix. See [matrix literals and operations](matrix-types.md).

### Intrinsic methods

Receiver operations use method syntax exclusively; the former free-function
names are not registered as language builtins. For example, `xs.get(i)`,
`xs.map(f)`, `m.toArray()`, `r.read()`, and `option.unwrapOr(fallback)`.
The receiver and eager arguments are evaluated once, left to right.
A user-defined function with a matching name does not intercept a method.
See [intrinsic methods](intrinsic-methods.md).

### Non-destructive record field updates

Mutable root bindings also support named record field assignment and
compound assignment, including mixed field/subscript paths. The nominal
layout and declared field types are preserved; only the changed path is
rebuilt after a successful RHS. Missing intermediate storage is a diagnostic.
No implicit Ref dereference or field insertion is supported.
See [value updates](value-updates.md).

### Compile-time constants

`const name = expression` and `const name: Type = expression` declare
immutable bindings whose initializers must be safely evaluable during
static checking. Unlike let, const may depend only on earlier const
bindings and the explicitly supported pure expression subset. The checked
backend receives an already folded literal. See [compile-time constants](constants.md).

### Nominal enum values

`enum Event { Idle, Move(i64, i64) }` defines a closed nominal tagged sum.
Construct variants using `Event.Idle` or `Event.Move(1, 2)` and
match with qualified variant patterns. Payloads are immutable values and
match coverage includes nested payload domains. See [enum types](enum-types.md).

### Unified member access

The single dot is the only member/qualification separator: `Type.member`
and `value.member` share the same source expression grammar. Resolution
distinguishes type names and runtime values before checking operations.
If both namespaces contain the visible qualifier, report an ambiguity
rather than silently choosing one. See [member access](member-access.md).

### User-defined methods

`fn Point.distance(self, other: Point) -> f64 { ... }` declares a
method on an existing nominal Struct or Enum, called exclusively with
`point.distance(other)`. The explicit receiver is a value parameter.
`mut self` changes only the local value; callers replace their value
explicitly if desired. See [user-defined methods](user-methods.md).

### Fixed-width numeric values

The typed interpreter supports signed and unsigned integer widths
8/16/32/64/128 and f32/f64. Defaults remain i64/f64. Literal fitting checks ranges
or rounds a decimal f32 literal directly to binary32. Width-changing
assignments of nonliteral values require an explicit conversion.
See [fixed-width numbers](fixed-numeric.md) for operators, conversions,
exact comparisons, and the runtime/bytecode boundary.

### Structural interface constraints

`interface Reader { fn read() -> i64; }` declares a method contract.
`fn[T: Reader](x:T)->i64 { x.read() }` checks the generic body against
that contract, and each type argument must provide the required methods.
Struct and Enum methods satisfy the contract implicitly; no impl block
or separate trait implementation is needed. Interface names are bounds,
not first-class runtime types in this slice. See
[interface constraints](interface-constraints.md).
