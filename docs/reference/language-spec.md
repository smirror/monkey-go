# Language specification

This reference describes the current Monkey language and its observable behavior.
Run checked examples with `run --types` or `run --engine=vm`. The default
interpreter skips static checking. See [typed execution](typed-execution.md).

## 1. Source, tokens and syntax

```monkey
// A line comment
/* A block comment */
let message = "Hello, Monkey!";
let pair: Tuple<i64, String> = (42, message); // typed execution
```

Source spans preserve the original source snapshot. A span is a half-open range
with zero-based UTF-8 byte offsets, one-based lines and rune columns. CRLF is a
single line break; lone CR and LF also start a line. Tabs count as one column.
Malformed tokens, incomplete strings/comments and parser errors are syntax
diagnostics, and a submission with any syntax diagnostics MUST NOT evaluate.
The REPL keeps collecting a multiline block after a lexical error until
its delimiters close. It rejects the entire submission before accepting
the next one.

Identifiers start with an ASCII letter or underscore; subsequent characters may
also be ASCII digits.
Reserved words are `fn`, `macro`, `let`, `const`, `true`, `false`, `if`,
`else`, `return`, `for`, `in`, `while`, `break`, `continue` and `match`.
`null` is an ordinary identifier, not a literal. The empty parenthesized
expression `()` is the Unit literal, including whitespace or comments
between delimiters. It is not an empty tuple.

A **contextual word** is still an identifier outside the syntax that gives
it a special meaning. For example, `let mut = 42` binds an immutable value
named `mut`, whereas `let mut x = 42` makes `x` mutable.

| Words | Special use | Ordinary use |
| --- | --- | --- |
| `struct`, `enum`, `interface` | Declare a named record, enumeration or interface | `let struct = 42` |
| `type` | Declare a distinct type: `type UserId i64` | `type(x)` calls a function |
| `method`, `impl` | Introduce a method or implementation with a receiver type | `fn impl<T>(x: T) { x }; impl<i64>(42)` |
| `mut`, `lazy` | Modify bindings or parameters (`lazy` marks a by-name parameter) | `fn(lazy, mut) { lazy + mut }` |
| `dyn` | Introduce a dynamic interface type such as `dyn Reader` | `let dyn = 42` |
| `defer` | Register a cleanup call or block in a function | `let defer = 42` |
| `import`, `from`, `as` | Bind a module or one exported value | `import utils` |
| `export` | Publish a top-level declaration from a module | `let export = 42` |
| `requires`, `ensures` | Introduce function preconditions and postconditions | `let requires = 42` |
| `quote`, `unquote` | Quote a macro body and splice a parameter inside it | Ordinary names outside the quoted body |
| `ident`, `expr` | Specify a macro parameter's syntax | `let expr = 42` |

In particular, at the start of a statement `method<T>` or `impl<T>`
followed by a receiver name can start a declaration. A following `(`
instead starts a call. Reserving these names would simplify that lookahead
but reject existing generic functions. The other declaration words need
only the next identifier to distinguish a declaration from a value use.

Line comments begin with // and terminate at a newline. Nested block comments
begin with /* and end with */. Comment syntax inside a string is literal; string
syntax inside a block comment has no effect. Double-quoted strings decode
backslash-n, backslash-t, backslash-r, escaped backslash and escaped double
quote. Unknown escapes are syntax errors. Raw newlines are accepted.

- `\xHH` consumes exactly two hexadecimal digits and emits **one byte**.
  `"\xC3\xA9"` equals `"é"`; `"\xFF"` is one byte, not U+00FF. As with
  other byte-preserving String operations this does not guarantee valid UTF-8.
- `\u{H}` consumes one to six hexadecimal digits and emits the UTF-8 encoding
  of one Unicode scalar. Empty braces, signs, separators, surrogates and
  values above U+10FFFF are errors. Both forms work in the literal parts of
  `f"..."`; decoded braces cannot start interpolation.
- Backticks enclose raw text. The next backtick ends it. Backslashes,
  double quotes, line endings, comments and braces inside are literal.
  To include a backtick, concatenate an ordinary quoted string. There is
  no raw interpolation prefix. `fmt` preserves the original token spelling.

```monkey
let pattern = `^\p{Han}+$`  // equivalent to "^\\p{Han}+$"
let document = `{"name":"言語"}`
let name = "\u{8A00}語"
```

An `f` immediately followed by a double quote starts an interpolated string.
Use a separator if an identifier `f` and a string begin consecutive statements.
Ordinary strings keep literal braces. In an interpolated string, `{{` and `}}`
produce one literal brace each. A single `{` starts a nonempty expression.
The matching `}` ends it. When a field starts with a HashMap literal, insert
a space between the opening braces, as in `f"{ {"key": 42}.len() }"`.
Nested expressions can contain records, comments, slices, strings and
other interpolations. A top-level colon in a field starts
a literal format specifier. It ends at `}` and cannot contain a brace,
double quote or line break. There is no second round of escape processing.

```monkey
let id = 42;
let owner = "猫";
f"{{{owner}}} id={id:04x}" // "{猫} id=002a"
```

The parser lowers each field to `expression.format("spec")` and joins the
parts with String addition, starting with a String even for a lone field.
Omitting the specifier passes `""`. The resulting program evaluates each
field and its method once in source order. A failure stops later fields.
Lowering happens before macro expansion. Each expression keeps its original
source span, and a format diagnostic can point to the colon and specifier.
There is no lookup of a global `format` or `string`. See
[scalar formatting](standard-library.md#scalar-formatting) for supported
formats and user methods.

Integer literals use ASCII digits and default to i64. Decimal integers are
either `0` or start with a nonzero digit. Use `0x` for hexadecimal, `0b`
for binary and `0o` for octal. Uppercase prefixes also work. For example,
`42`, `0x2A`, `0b101010` and `0o52` have the same value.

Leading zeros in unprefixed integer literals are a syntax error, including
`00`, `010`, `0_10` and `08`. To preserve the old octal value of `010` or
`0_10`, write `0o10` (eight). Write `10` for decimal ten. This applies to
literal patterns and Tensor ranks. Replace `Tensor<i64,010>` with
`Tensor<i64,0o10>` or `Tensor<i64,8>` to keep rank 8.

Decimal floats and string conversions are unchanged. `010.5` evaluates to
10.5, `int("010")` returns 10 and `i64.parse("010")` returns `Ok(10)`.
A negative sign is a unary operator. See [fixed-width numbers](fixed-numeric.md)
for wide integer literals and contextual fitting.

Float tokens use digits, optional fractional part with digits on both sides of
the dot, and/or exponent e/E with optional sign and mandatory digits. They
are decimal. Overflowing or invalid literals are syntax diagnostics.

The for syntax is '[label:] for [mut] binding in expression { statements }'.
A binding is an identifier or an irrefutable tuple/struct pattern. A
while loop may also have a label. Both if and while accept an ordinary
expression or `let pattern = expression` before the block. Parentheses
are optional expression grouping. Only if accepts an optional else branch.
An `else` may introduce a block, another `if`, or another `if let`.
For example, `if a { 1 } else if b { 2 } else { 3 }` is shorthand for
`if a { 1 } else { if b { 2 } else { 3 } }`. The same scope rules apply,
and an operator after the chain applies to the whole expression.

Function parameters are
comma-separated identifiers, optionally prefixed with lazy, mut, or lazy mut
(in that order for a mutable by-name parameter). Function and macro
bodies use braces. A named function declaration uses `fn name(parameters) { ... }`;
an anonymous function expression uses `fn(parameters) { ... }`. A qualified
method uses `method Type.name(self, ...) { ... }`. Array and hash literals use brackets and braces respectively.
A comma inside parentheses constructs a fixed tuple, such as (1, "text")
or (1,). Empty parentheses remain Unit. Destructure a tuple with
let (x, y) = value, or let mut (x, y) for mutable leaves. All names are
installed after the complete initializer and pattern succeed. See
[tuple types](tuple-types.md).
Statements may have trailing semicolons; break/continue without semicolons
require a newline, closing brace or EOF. This is not an exhaustive grammar;
parser recovery messages and malformed-source edge cases are covered by the
parser tests.

### Type annotation syntax

A let or let mut binder may be followed by colon and a type expression.
Function parameters (including lazy/mut) may have the same annotation;
a function may specify its result after ->. The separate type grammar is:

```text
type       = atom { "|" atom }
atom       = primary { "?" }
primary    = [ module "." ] name [ "<" type { "," type } [ "," ] ">" ]
           | "Tensor" "<" type "," rankLiteral [ "," ] ">"
           | "dyn" ( contract | "(" contract { "+" contract } ")" )
           | "[" type [ ";" ] "]"
           | "{" type ":" type "}"
           | "(" [ type [ "," [ type { "," type } [ "," ] ] ] ] ")"
           | "fn" [ "<" typeParameter { "," typeParameter } [ "," ] ">" ] "(" [ parameter { "," parameter } [ "," ] ] ")" "->" type
parameter  = [ "lazy" ] type
typeParameter = name [ ":" contract { "+" contract } ]
contract   = [ module "." ] name
```

Examples: i64, [i64?], {String: [i64?]}, (i64, Bool), i64 | None,
fn(lazy i64) -> String, (fn(i64) -> i64) | None.
The collection and Option shorthand is normalized to the existing named type
constructors: `[T]` = `Array<T>`, `[T;]` = `Matrix<T>`, `{K: V}` = `HashMap<K,V>`,
`(A, B)` = `Tuple<A,B>`, `T?` = `Option<T>`.
`Tensor<T,1>` and `Tensor<T,2>` also resolve to `Array<T>` and `Matrix<T>`,
respectively. These spellings do not introduce new runtime types or nullable references.
`[T;]` denotes a rectangular rank-two Matrix, not a fixed-length Array.
`[[T]]` remains an Array of Arrays. `[T; N]` is not a type annotation.
`()` denotes Unit, `(T)` groups, and `(T,)` denotes a singleton tuple.
Postfix `?` binds more tightly than union: `T? | U` differs from `(T | U)?`.
Repeated suffixes nest Option rather than flattening it. A function result
consumes a full type expression, so `fn()->T?` returns Option while
`(fn()->T)?` is an optional callable. In value expressions `?` is still
propagation. Likewise, `fn(i64) -> i64 | None` returns a union, while
`(fn(i64) -> i64) | None` is a union of a function and `None`. Editor
hover text and module signatures use `|` and retain these parentheses.
`Tensor<T, 1>` and `Tensor<T, 2>` normalize to Array and Matrix respectively. Fixed ranks range from 0 through 64. `Tensor<T>` has runtime rank. `rank()` and `size()` are available for Array, Matrix and
Tensor. The latter counts logical elements, including broadcast repetitions.
Angle brackets delimit type parameters and arguments. For example,
`fn id<T>(x: T) -> T { x }` declares a generic function and `id<i64>(42)`
selects its type argument. In declarations (`fn id <T>`) and type annotations
(`Array <i64>`) there is no competing comparison, so a gap is harmless.
In an expression the opening `<` must touch the callee: `id <i64>(42)`
parses as comparisons, and `fmt` preserves that distinction. Ordinary
comparisons such as `x<y` do not have a complete call suffix.

A call result or an indexed callable can also take explicit type arguments:

```monkey
fn make() -> fn<T>(T)->T { fn<U>(x: U) -> U { x } }
let fns = (make(), make());
((make())<String>("a"), fns[0]<i64>(42))
```

For a call result or index with **multiple** explicit type arguments,
write a final comma before `>`: `make()<i64, Bool,>(42, true)`. Without
it, `[one()<x,y>(0)]` still means `[one() < x, y > (0)]`, two comparisons.
This also applies inside a call's argument list. A single type such as
`Tuple<i64,Bool>` has no outer separator. Named calls and field selections
keep their existing optional trailing comma.

The callee is evaluated once before its arguments. Use `fs[i](42)` for an
ordinary indexed call. A constant in-range tuple index is definite. An Array
or HashMap lookup can be missing: handle `None` before calling, even with
explicit type arguments. There is no implicit unwrap.
Quantified callable types such as `fn<T>(T) -> T` may occur in annotations.
A type parameter may have a named [interface bound](interface-constraints.md),
for example `fn<T: Reader>(T) -> i64`.
See [explicit generic declarations](explicit-generics.md).
Type names are not value identifiers; macro identifier parameters do not
substitute type names. Macro parameters use `: ident` and `: expr` to
describe the syntax they accept in both execution modes.

Unchecked execution rejects type annotations on declarations and function literals.
Use typed execution to check types before evaluating. Plain check parses
and expands macros only; check --types also checks names and types.
See [static type checking](type-checking.md).

### Tagged match expressions

A match evaluates its subject once and tries arms in source order.
Separate arms with commas, including after a block (`pattern => { statements }`).
A line break cannot replace a comma. The final comma remains optional.
Tag patterns include `Option.Some(p)`, `Option.None`, `Result.Ok(p)`,
`Result.Err(p)` and user-defined Enum variants. They can nest and can use
`_` to ignore a value or an identifier to bind it immutably. Every arm has its own lexical scope.
A matching arm contributes its normal value to the match expression;
return, loop control and diagnostics propagate. The unchecked interpreter
reports an unmatched subject as a runtime diagnostic. Static analysis
rejects non-exhaustive and unreachable/incompatible tagged arms before
execution. Scalar literal patterns use existing exact equality. Bool and Unit
have finite coverage; open numeric and string domains need a wildcard or
binding for the remaining values. Tuple patterns have fixed arity and recursively match positional elements.
Named Struct patterns select fields by name. An optional Bool guard
(`pattern if condition => expression`) runs after binding the pattern.
A false guard continues to the next arm. Guarded arms do not count
toward exhaustive coverage.
A [conditional binding](pattern-matching.md#conditional-binding) uses
one refutable pattern. `if let` has match-arm scopes and an implicit
wildcard fallback. Omitting else discards the successful branch's value.
`while let` creates a fresh set of bindings for each successful test and
stops on mismatch. Neither form takes a guard.

## 2. Evaluation and operators

```monkey
let n = 10;
n + 3; // 13
n / 3; // 3
n % 3; // 1
1 == 1.0; // true
```

In dynamic execution a mutable binding may change its value's type.
In typed execution it retains its declared or inferred type.
Expressions normally evaluate once, left to right; logical short circuit,
lazy parameters, and macro expansion are explicit exceptions. Array elements
and ordinary call arguments are evaluated in source order. Hash literal pairs evaluate key then value in source order.
Repeated equal keys retain the last value; keys(), values() and entries()
enumerate canonical key order.

Precedence, highest first:

| Level | Syntax | Associativity |
|---|---|---|
| Subscript, member access, propagation | `a[i]`, `a[i, j]`, `x.field`, `x?` | Left |
| Call | f(args) | Left |
| Prefix | !, unary -, ~ | Prefix |
| Multiplicative | *, /, % | Left |
| Additive | +, - | Left |
| Shift | <<, >> | Left |
| Bitwise AND | & | Left |
| Bitwise XOR | ^ | Left |
| Bitwise OR | \| | Left |
| Ordered comparison | <, <=, >, >= | Left |
| Equality | ==, != | Left |
| Logical AND | && | Left |
| Logical OR | logical OR (two vertical bars) | Left |
| Assignment | =, +=, -=, *=, /=, %=, &=, \|=, ^=, <<=, >>= | Right |

In expressions a single vertical bar is bitwise OR. In a type it separates union members.
See [integer bit operations](fixed-numeric.md#bit-operations) for the width and shift rules.
Parentheses override grouping. Ordered comparisons are binary, not mathematical
comparison chains. && and logical OR return Boolean results and do not evaluate
an unnecessary right operand. ! returns the negation of truthiness.

The default integer type is signed 64-bit i64. Arithmetic is checked: addition, subtraction,
multiplication, division and negation overflow, division by zero, and remainder
by zero are terminating runtime diagnostics. Integer division truncates toward
zero; a nonzero remainder has the dividend's sign. MinInt64 % -1 is zero.

The default floating-point type f64 is finite IEEE 754 binary64, with nearest-even rounding. Mixed Integer/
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
and recursively equal payloads. Equality of matrices and tensors includes
their shapes. Functions, builtins, Range, Iterator and Stream retain identity.
Closure state is not traversed. != negates ==. No implicit unwrapping of
Option or Result. Hashable keys are integers, Booleans, Strings and
[defined types](type-declarations.md) based on these kinds.
Host-injected cyclic containers are compared by visited object pairs; they do
not cause unbounded traversal. Host objects must be valid and not mutated
concurrently during equality. Non-finite numeric payload comparisons diagnose
as before. Array/HashMap operations are non-destructive: assignments and
argument passing may share storage, but normal Monkey operations cannot
mutate another binding's collection. Explicit nested updates must
preserve value independence.

## 3. Bindings, scopes and control flow

```monkey
let mut total = 0;
for i in range(1, 5) { total += i; }
fn add(a, b) { a + b }
if total == 10 { add(total, 2) } else { 0 }; // 12
```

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
uses the integer remainder rules of %, including the zero-divisor error.

An ordinary if selects only one branch. Its block executes in the surrounding scope
(not an implicit new lexical scope). With else, it returns the selected
branch's last evaluated statement. Without else, it discards ordinary body
results and returns Unit on either condition; all control-flow exits still
propagate. false and Unit are falsey; all other ordinary values are truthy,
including zero, empty strings, empty collections, None and Err. Tests of
presence/success use explicit predicates rather than truthiness. The opt-in
static analysis requires Bool for ordinary if/while conditions, ! and logical operands;
the compatibility-mode runtime retains existing truthiness.

for evaluates its iterable once in the outer scope, then iterates Array,
Iterator or Range values. A Range is lazy; range(stop), range(start, stop), and
range(start, stop, step) use integer arguments, default start 0 and step 1,
exclusive stop and a nonzero signed step. Iteration does not wrap at int64
bounds. Each iteration of for creates a fresh child scope and fresh loop
bindings (immutable by default; for mut makes every bound leaf mutable).
Tuple and struct patterns follow the same irrefutability, duplicate-name and
shape rules as let; decomposition is atomic and failure is not a filter.
For example, `for (key, value) in table.entries() { ... }` binds both
components. Both the interpreter and VM support product bindings.
An [Iterator](iterator.md) starts a fresh cursor for each traversal.
[`enumerate`, `zip` and `flatMap`](iterator.md#combining-iterators) are lazy.
Indices restart at zero, pairs pull the left side first, and each inner
iterator is drained before the next outer element is requested.
A [Stream](../design/stream-boundary.md) is consumed explicitly and cannot
be passed to `for-in`.
Bounded SMT supports immutable Array iteration with product patterns.
Each while condition executes in the outer scope; its body also creates a fresh
child scope per iteration. Assignments to mutable outer bindings remain
visible. Body-local names do not persist into the next iteration. Both loops discard
body results and return Unit on normal completion or break.

```monkey
let mut visits = 0;
outer: for i in range(3) {
    for j in range(5) {
        if j == 2 { break outer; }
        visits += 1;
    }
}
visits; // 2
```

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

A targeted control statement is consumed only by its target loop.
The target loop's normal completion or break yields Unit. Neither bare nor
targeted control may cross a function or deferred-argument boundary; control
inserted by macro expansion that violates this boundary is diagnosed if
evaluated. Return and diagnostics propagate through all loops.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0); // 42; argument is never evaluated
let mut n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1); // 3; n is now 2
```

### Deferred cleanup

Inside a function, `defer` registers a call or block for the end of the
**current block**, not necessarily the end of the function. The statement
and its cleanup have type Unit. If an operation returns a Result, handle
it explicitly inside a cleanup block or wrapper function. A standalone
statement in a cleanup block cannot implicitly discard a Result, even
when the block ends with `()`.

```monkey
fn demo() {
    let mut x = 1;
    defer print(x);
    defer {
        print(x);
        print("done");
    }
    x = 2;
    ()
}
demo() // prints 2, done, 1 on separate lines
```

- `defer f(args)` evaluates the callee (including any receiver) and eager
  arguments once, in normal order, **at registration**. Only the outer call
  is postponed. A `lazy` parameter retains its usual by-name behavior. If
  evaluation exits before registration completes, the call is not queued.
- `defer { statements }` registers one cleanup. Its statements run in source
  order **at exit**, with normal closure capture. A `return`, `break`,
  `continue` or `?` cannot transfer control out of this block. An inner
  function or loop can still handle its own control transfers.
- Registration is a statement, not an expression. Top-level registration,
  `defer x = 1` and `defer cleanup()?` are invalid. Call a function named
  `defer` with `defer(x)`. `defer (fn() { print(1) })()` registers the
  closure call; `defer(fn() { print(1) })()` calls a function named `defer`
  and then calls its result. Prefer a block to avoid this ambiguity.
  Macros expand before execution, so place a macro invocation inside a
  deferred block rather than registering it as a runtime call.

```monkey
fn visit() {
    for i in range(3) {
        defer print(i);
        if i == 0 { continue }
        if i == 1 { break }
    }
    print("after")
}
visit() // prints 0, 1, after
```

Each executed block (including a branch, match arm or loop iteration) runs
its registrations exactly once, last first. Normal completion, `return`,
propagation of `None` or `Err`, and loop transfers unwind only the blocks
being left, innermost first. Evaluate the result before running cleanups;
their Unit results do not replace it.

Runtime errors also unwind pending cleanups. A failing cleanup does not
skip other registrations. The original runtime error, or the first cleanup
failure if there was none, is reported first. Later failures follow at
their own source locations. `defer` is not an ownership check or a guarantee
against nontermination or forced process termination. Cleanup code runs
synchronously with the same host capabilities and call limits as ordinary
code. The VM bounds pending registrations and saved operands. Neither
engine provides a separate time or instruction budget for cleanup. A host
that terminates execution cannot rely on pending cleanups to run.

### Functions

```monkey
fn add(a, b) { a + b }
let alias = add;
alias(20, 22); // 42

fn identity<T>(x: T) -> T { x } // typed execution
identity<i64>(42); // 42
```

A named function declares an immutable binding at the point of declaration.
`fn name(...) { ... }` has the same semantics as
`let name = fn(...) { ... }`, including the declaration's result value,
lexical scope, self-recursion and shadowing. It may be used inside a block
or another function. An optional trailing semicolon is allowed.
Anonymous function literals remain expressions; use `let mut name = fn(...)`
for a reassignable function-valued binding. There is no general hoisting.

In checked code, consecutive immutable function declarations in the same
statement list can refer to one another, including inside a block. The
following example infers `Bool` for both functions:

```monkey
fn isEven(n: i64) { if n == 0 { true } else { isOdd(n - 1) } }
fn isOdd(n: i64) { if n == 0 { false } else { isEven(n - 1) } }
isEven(42); // true
```

A declaration that shadows a visible name (including a builtin or a name
already in the group) starts a new group. Earlier closures keep their old
binding. A different statement, an explicit type parameter list, a type
annotation on the `let` binding itself, a mutable binding or a new REPL
submission ends the group. Parameter and return annotations are allowed.
The group installs all function cells before capturing any forward references;
no function body runs at declaration time. The last declaration still yields
its function. Unchecked execution retains sequential capture.

A top-level named function with an explicit result type, no type parameters
and explicitly typed, immutable, eager parameters may carry
[verification clauses](verification.md) before its body.

```text
fn inc(x: i64) -> i64
    requires { x < 9223372036854775807 }
    ensures(r) { r - 1 == x }
{ x + 1 }
```

Both clauses are optional and may appear once, in that order. Each holds a
single `Bool` expression built from the parameters, numeric and boolean
literals, parentheses and prefix or infix operators. On an [Option parameter
or result](verification.md#checking-an-option-result), the built-in methods
`isSome()` and `unwrapOr(fallback)` are allowed. The fallback must itself
be a pure expression in this subset. Other calls and assignments are
excluded. Only the postcondition sees the extra result binding, which
must have a different name from every parameter. The words `requires` and
`ensures` remain identifiers elsewhere. Static analysis checks the clauses.
Execution erases them and preserves all runtime checks.

Functions are first-class closures over the lexical bindings visible when
created. Mutable captured cells are shared; later declarations, including
REPL submissions, cannot change their identity or introduce previously
unbound names into that capture. Named functions and direct let/let mut function-literal
declarations support self-recursion. Only the checked groups described above
extend capture to later bindings. See [return inference](type-checking.md).
Each user-defined function takes a fixed number of positional arguments.
Parameter names and local mutability do not affect function type identity.
The ordered parameter types, by-name modes and result type do. Each call
creates a child scope. Parameters are immutable unless prefixed with mut.
Normal arguments evaluate once, left to right, before the body.
By-name arguments capture the caller's expression and visible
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

```monkey
macro twice(x) { x + x; };
twice(3 + 1); // 8
```

```monkey
macro remember(name: ident, value: expr) { let name = value; name + 1; };
remember(saved, 40); // 41
saved; // 40
```

Top-level macro name(parameters) { ... } definitions are registered
before runtime evaluation and removed from the executable program. Macro
calls are expanded as syntax templates, outside-in, before evaluation; an
unused argument is neither expanded nor executed. Repeated occurrences
execute independently. Macro parameter annotations describe syntax.
`name: ident` accepts only an identifier and can substitute a binding
position. `value: expr` and plain `value` both accept an expression,
including in quoted macros. Refer to a parameter by its name in the template;
there is no `$name` parameter or substitution syntax. Introduced names are hygienic, private to the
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
### Explicit expression splices

Write `quote` immediately after a macro's parameter list to mark each
insertion explicitly. In the example `x` belongs to the returned function,
while `unquote(x)` inserts the caller's expression even under that binder.

```monkey
macro offset(x) quote {
    fn(x) { x + unquote(x) }
}
let x = 12
let add = offset(x + 1)
add(29) // 42
```

The `let name = macro(...)` spelling accepts the same marker. Quotation
covers the whole block, including nested functions, loops and arrays.

```monkey
let sum = macro(items) quote {
    let mut total = 0
    for items in unquote(items) {
        total += items
    }
    total
}
sum([10, 20, 12]) // 42
```

Inside that block only a direct `unquote(parameter)` call splices syntax.
The argument must name a macro parameter. Arbitrary computations, nested
macro definitions and `: ident` parameters are syntax errors in this form.
Use the ordinary template form for explicit caller bindings. Outside a
quoted body, `quote` and `unquote` remain ordinary names. Argument syntax
inserted from the caller is never reinterpreted as an unquote directive.

The parser gives parameters and their explicit splices a private syntax
context. Expansion then uses the usual template machinery. Each insertion
copies the original expression and its source location. Splicing twice
can therefore execute an effect twice, and splicing inside a returned
function defers the effect until the function runs. Expansion cannot call
runtime functions, inspect values or perform I/O. The resulting code is
subject to the usual name, type and [constant](constants.md) checks.

Both template forms share the depth limit above and a cumulative limit
of 65,536 syntax-node visits during template substitution and argument
copying per expansion pass. These checks also bound repeated duplication
across distinct macros. Exceeding either limit produces a macro diagnostic
before execution. The next submission gets a fresh budget.

## 5. Values and collections

```monkey
let xs = [1, 2, 3];
xs[-1]; // 3
xs.get(3); // None
"日本"[1]; // 本
{"a": 42}["a"]; // 42
```

Runtime type names include INTEGER, FLOAT, BOOLEAN, STRING, ARRAY, HASHMAP,
FUNCTION, BUILTIN, RANGE, OPTION, RESULT and UNIT. type(value)
returns a String name, not a static type object.

String length/indexing count UTF-8 decoding units, not grapheme clusters.
Negative Integer indices count from the end (-1 is last). Indexing returns a
one-unit String directly, preserving its bytes. Array indices use the same
negative-index convention and return the actual element. HashMap subscripting
uses the key's hash identity. Negative integers are ordinary keys. Defined
keys retain their nominal identity. Floats cannot be keys. For all three,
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
exact numeric comparison. String sort is lexicographic byte order. `keys()`,
`values()` and `entries()` enumerate the same [canonical key order](hashmap-order.md).
Hash literals evaluate pairs in source order, even when keys repeat.
The printed representation does not specify an enumeration order.
[HashMap membership and updates](hashmap-order.md#membership-removal-and-merging)
use the same key identity. `contains` tests presence, `remove` drops the
key, and `merge` prefers the right entry. Both map operations preserve
the original values.

## 6. Explicit absence, recoverable failure and diagnostics

```monkey
Option.Some(42).unwrapOr(0); // 42
Option.None.unwrapOr(0); // 0
Result.Ok(21).andThen(fn(x) { Result.Ok(x * 2) }); // Ok(42)
Result.Err("missing").orElse(fn(e) { Result.Ok(0) }); // Ok(0)
```

Unit has exactly one ordinary value (), with runtime type UNIT. All
Units compare equal, independently of host object identity; Unit is distinct
from every other type, is falsey under the current dynamic rules, is not
hashable, and can be stored, passed, returned and wrapped as a payload.
Option represents presence or absence. Option.Some(()) is present and differs from
Option.None. isSome() tests presence. Result represents Ok or Err with an ordinary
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
unchanged. In typed functions, postfix `?` can propagate Option/Result failure.
In expression-prefix position, `?` immediately followed by an identifier
instead denotes a [typed hole](type-checking.md#typed-holes). It requests
an expected type and visible bindings, and has no runtime value.
See [failure propagation](failure-propagation.md) and the checked
[Option and Result transformations](standard-library.md#option-and-result-transformations).
There is no try/catch.

Runtime diagnostics stop the current submission and propagate through
functions, loops, operators, macros and builtin callbacks. They carry
kind, message, location and entered user-function/macro call frames ordered
innermost first. Operand errors preserve their original location and stack.
The host distinguishes syntax, macro, runtime and IO diagnostics from values.
Import statements also trace their source locations.
No Go panic is a language-level failure mechanism. A failed submission does
not roll back earlier executed statements or registered macro definitions.
A parse failure prevents runtime evaluation and macro registration.

There is no `null` literal. Empty submissions have no result, distinct from Unit.
Direct indexing returns a value or None, not a uniform Option&lt;T>.

## 7. Host capabilities and standard library

```monkey
print("Hello", args());
let line = input("Name: ");
```

A session owns its runtime and macro environments. Separate sessions are
independent; the host serializes calls to the same session. Empty or
comment-only input has no language value (host nil is distinct from Unit).
Source parsing and macro expansion precede evaluation. Plain check performs
only parsing and expansion, and check --types also checks types. Neither
executes user expressions. Both `run --types` and `repl --types` check before execution.
Selecting `--engine=vm` always checks. See [execution modes and migration](typed-execution.md).
CLI run emits explicit print output, not the last expression; REPL displays
the last value, and reports diagnostics separately. args returns a fresh
array of program arguments, excluding the source filename. print uses the
session's writer and yields Unit; output failure is an IO diagnostic.

For numeric and string conversions, string methods, and other built-in
operations, see [standard library](standard-library.md).

`readFile` and `writeFile` require explicit session-owned rooted file grants.
The compatibility names `read_file` and `write_file` use the same grants and return types.
User declarations can shadow each spelling independently.
Read/write are independent; zero grants deny. Only relative localized slash
paths within the trusted root are accepted, UTF-8 regular-file text only,
at most 16 MiB per operation. Read returns Ok(text); write returns Ok(byte
count). Recoverable failures return Err(stable code), never raw OS paths or
error strings. [Binary file operations](standard-library.md#binary-files)
in `std:fs` use the same grants with a 1 MiB limit, preserve arbitrary bytes
as `[u8]` and require checked execution. Writes are non-atomic. Grant only a
trusted, dedicated directory.

input() / input(prompt) uses the session's single shared line reader. It
returns Ok(Some(line)) for a line, including empty lines, Ok(None) at EOF,
and Err(stable code) on read/prompt failure or unavailable input. LF/CRLF
are removed; a final unterminated line is accepted, stripping its final CR.
The scanner buffer limit is 1 MiB. Invalid UTF-8 is Err(invalid_utf8).
Prompt output has no added newline. A nil input capability denies input.
REPL source and program input consume the same stream sequentially, but
only the source collector interprets commands or multiline syntax.

[inputStream()](../design/stream-boundary.md) returns a one-shot Stream&lt;String>.
The compatibility spelling `input_stream()` uses the same session input.
Aliases share progress. A terminal operation releases the lease on EOF,
a take limit or failure. Explicit close ends incremental consumption early.
Use `stream.use(fn(lines) { lines.next() })` to release the input when
the callback exits, including on a diagnostic.

## 8. Module loading

A module can mark named top-level declarations with the contextual word
`export` or provide a final literal export map, but not both.
`export fn add(a, b) { a + b }` publishes `add` just like a private declaration followed
by `{"add": add}`. Ordinary identifiers named `export` remain valid.
This example uses the unchecked interpreter. For checked execution use
[typed module exports](typed-modules.md) and dot access.

```monkey
// math.mk
export fn add(a, b) { a + b }
```

```monkey
// main.mk (run with --module-root .)
import math;
print(math["add"](20, 22)); // 42
```

```ebnf
importStmt = ( "import" path [ "as" name ] | "import" string "as" name
             | "from" ( path | string ) "import" name [ "as" name ] ) ( newline | ";" )
path       = name { "." name }
```

Imports introduce immutable bindings in the current scope. `import a.b`
binds `b` to the module at `a/b.mk`. A leading `std.` selects an embedded
module (`std.math` becomes `"std:math"`), which requires checked execution.
`as` overrides the default name. A quoted path is used as written, without
adding `.mk`, and requires an alias for a whole-module import:
`import "../foo.mk" as foo;`.

`from utils import n` binds one exported value, not the module. Both
`from utils import n as x` and `from "utils.mk" import n as x` bind it
as `x`. Types, wildcards and lists are not supported. Unchecked code
selects `utils["n"]` from the export map; checked code uses `utils.n`
on the namespace.

**Migration:** The old `import(...)` expression no longer loads modules.
Replace a call that loaded `lib.mk` into `m` with `import lib as m;`.
For an inline call, bind the module locally first, then use the binding:
`import std.math as math; math.sqrt(4.0)`. End each import statement with
a newline or semicolon. Statements invoke the builtin directly, even if a
user-defined function named `import` is in scope. That function remains
callable like any other function.

Checked imports accept
[embedded module names](standard-library.md#embedded-monkey-modules) and,
when a module root is supplied, rooted relative `.mk` file paths.
The reserved `std:` prefix never resolves to a host file. Loading a file
module requires an explicit host-owned module-source capability, independent
of file-I/O grants. See [typed module exports](typed-modules.md) for the
checked export and namespace rules.
Source loading is rooted, relative, UTF-8, regular-file text limited to
16 MiB for the filesystem adapter. Relative .mk paths are normalized from
the importing module's logical directory; the result MUST stay within the
root. Absolute paths, colon, backslash, NUL and invalid UTF-8 are rejected.
The host supplies a logical entry path (root-relative if omitted); Execute's
diagnostic filename MUST NOT grant filesystem access. REPL imports initially
resolve relative to the root.

Modules evaluate with independent runtime and macro environments, but the
same explicitly granted I/O capabilities and original program arguments.
In unchecked mode the returned HashMap is the public namespace, containing only String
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
Import statements add frames; callback-invoked imports use the
ordinary callback diagnostic contract. Plain `check` parses and expands the
supplied source and rejects unresolved holes. With `--types` the checker resolves granted
literal-path imports and checks an immutable export namespace. Checked
code uses dot access. See [typed modules](typed-modules.md).
The ordinary unchecked HashMap module rules above remain unchanged.

## 9. Additional language features

The following features have focused reference pages. HashMap display order,
host timing and allocation, and unspecified evaluation order are not
portable program guarantees.

### Independent type declarations

`type Name Base` introduces a distinct nominal identity in checked source,
including for closed composite and callable bases. The `=` form, transparent
aliases and generic independent declarations are not supported. A typed
value does not convert implicitly to or from its base. `underlying(x)`
explicitly returns the immediate base value. See [type declarations](type-declarations.md)
for migration, supported bases, operations and conversion rules.
Nominal types and contracts use their own declaration keywords:
`struct Name { ... }`, `enum Name { ... }` and `interface Name { ... }`.
A type declaration is not a value binding; `type(value)` retains its builtin meaning.
See [type declarations](type-declarations.md).

### Array, String and Matrix value slices

`a[start:stop]` selects a half-open interval of an Array or String.
Both endpoints are optional: start defaults to zero, stop to the
receiver's length. Explicit endpoints must be i64. A negative endpoint
is relative to the end; endpoints are clipped to the inclusive range
from zero to length. If stop precedes start, return an empty value of the
same collection type, not None. Strings use Unicode code points, not
UTF-8 bytes or grapheme clusters.

```monkey
let mut a = [1, 2, 3, 4]
let b = a[1:3]
a[1] = 99
b // [2, 3]
"日本語🙂"[-2:] // 語🙂
a[:2] // [1, 99]
a[8:2] // []
```

Evaluate the receiver, then each present endpoint once from left to right;
runtime errors and control transfers stop evaluation. Slices are ordinary
values, not mutable views; nested values keep value semantics. Boxed arrays preserve independent
Go-host element slots. Experimental immutable array storage shares ranges
covering at least half the original base, copies small ranges, and flattens
nested views. Strings materialize their selected code points. Array storage
policy defaults are unchanged.

After a lookup, `a[i][:]` selects the entire row and `a[i][lo:hi]` selects
part of it. If the lookup is absent, the result is None and neither bound
runs. A present but empty slice is still an Array or String. This does not
unwrap stored Option values.

A Matrix accepts a pair of ranges in row, column order. Each range clips
independently using the same rules. Both dimensions are preserved, even if
either is zero. The result is a Matrix, not a nested Array.

```monkey
let rows = [[1, 2], [3, 4]]
rows[1][:]      // [3, 4]
rows[9][1/0:]   // None; the bound is skipped
let m = [1, 2, 3; 4, 5, 6; 7, 8, 9]
m[0:3, 0:3]     // all three rows and columns
m[1:, :-1]      // [4, 5; 7, 8]
m[:, 2:1]       // Matrix(3, 0)
```

The interpreter in both modes and the checked VM support these bracket slices.
Array, Matrix and Tensor also expose `sliceAxis(axis,start,stop)`.
For non-unit steps, iterate `range(start, stop, step)` and explicitly
handle missing indices. Unlike a clipped slice, this visits the specified
indices, including out-of-bounds ones. `sliceAxis` selects one contiguous
axis and is not a stride operation either. Step syntax, mixed
coordinate/range pairs, slice assignment and constant
folding of bracket slices are unsupported. For the verifier's separate
`sliceAxis` subset see [SMT verification](verification.md).

### Subscripts and indexed value updates

Commas and consecutive brackets describe the same coordinate path:
`a[i][j]`, `(a[i])[j]` and `a[i, j]` are equivalent. The forms can mix,
as in `rows[i][key, j]`. For nested Arrays and HashMaps, consecutive
brackets show the nesting. For rectangular data, prefer `m[i, j]` and
`t[i, j, k]`. A Matrix still requires exactly two coordinates; `m[i][j]`
does not fetch or allocate an intermediate row. A nested Array, by
contrast, supports `a[i]` on its own.

For reads, the receiver is evaluated once, followed by the coordinates in
order. Each intermediate lookup must be present; absence returns None without
evaluating later coordinates. Stored Option values are not implicitly unwrapped.
The last coordinate uses the ordinary direct-index contract.
Array and HashMap update paths must have a mutable root binding. They
rebuild the changed path, evaluate indices and RHS at most once, and return
the new leaf value. See [value updates](value-updates.md) for failure and map
insertion rules. A slice can precede an index path (`a[1:][0]`) or follow
one (`a[i][:]`). Use `m[r0:r1, c0:c1]` for a rectangular Matrix slice.

### Checked failure propagation

In a checked function with a known Option or Result return type, postfix
`?` extracts the success payload or returns the original failure tag.
It cannot cross a deferred argument boundary or propagate runtime
diagnostics. See [failure propagation](failure-propagation.md).

### Shared state and closures

Mutable lexical bindings can be captured by closures. No public Ref type or
factory is provided. See [shared state](ref-types.md).

### Rectangular matrices

`[1, 2; 3, 4]` constructs a Matrix, distinct from an Array of Arrays.
Each row must have the same nonzero width. `[1, 2;]` is a one-row Matrix;
`[1; 2]` is a one-column Matrix. See [matrix literals and operations](matrix-types.md).

### Intrinsic methods

Receiver operations use method syntax exclusively; the former free-function
names are not registered as language builtins. For example, `xs.get(i)`,
`xs.map(f)`, `m.toArray()`, `table.entries()` and `option.unwrapOr(fallback)`.
The receiver and eager arguments are evaluated once, left to right.
A user-defined function with a matching name does not intercept a method.
See [intrinsic methods](intrinsic-methods.md).

### Non-destructive record field updates

Mutable root bindings also support named record field assignment and
compound assignment, including mixed field/subscript paths. The nominal
layout and declared field types are preserved; only the changed path is
rebuilt after a successful RHS. Missing intermediate storage is a diagnostic.
No implicit dereference or field insertion is supported.
See [value updates](value-updates.md).

### Compile-time constants

`const name = expression` and `const name: Type = expression` declare
immutable bindings whose initializers must be safely evaluable during
static checking. Unlike let, const may depend only on earlier const
bindings and the explicitly supported pure expression subset. See [compile-time constants](constants.md).

### Nominal enum values

`enum Event { Idle, Move(i64, i64) }` defines a nominal tagged sum.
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

`method Point.distance(self, other: Point) -> f64 { ... }` declares a
method on an existing Struct, Enum or defined type. Use `point.distance(other)`
to call it or `point.distance` to capture the receiver once in a fresh
[bound method value](user-methods.md#bound-method-values). Its signature
omits the receiver and retains method-local type parameters.
`mut self` changes only the local value; callers replace their value
explicitly if desired. See [user-defined methods](user-methods.md).

### Type members

An inherent `impl Type { ... }` block can declare instance methods,
associated functions and constants. In `impl Point`, `get(self)` declares
an instance method called as `p.get()`. A typed first parameter such as
`get(self: Point)` declares an associated function called as `Point.get(p)`
and triggers a warning in `check --types`. Use `get(point: Point)` to make
the explicit argument clear. Access constants through the type, as in
`Point.DEFAULT_X`. An associated function can be passed as a value. See
[member access](member-access.md#inherent-implementations) for examples,
generic owners and module exports.

### Fixed-width numeric values

The typed interpreter supports signed and unsigned integer widths
8/16/32/64/128 and f32/f64. Defaults remain i64/f64. Literal fitting checks ranges
or rounds a decimal f32 literal directly to binary32. Width-changing
assignments of nonliteral values require an explicit conversion.
See [fixed-width numbers](fixed-numeric.md) for operators, conversions,
exact comparisons, and constant expressions.

### Explicit interface constraints

`interface Reader { read(self) -> i64 }` declares a method contract.
Separate signatures with commas, as in `interface Pair { left(self) -> i64, right(self) -> i64 }`.
A trailing comma after the final signature is optional; semicolons are not valid separators. See the
[interface migration example](interface-constraints.md#contract-and-syntax).
`fn<T: Reader>(x: T) -> i64 { x.read() }` checks the generic body against
that contract, and each type argument must provide the required methods.
A Struct, Enum or defined type satisfies the contract through an explicit
`impl Type: Interface { ... }` block. Within the contract and implementation
block, the enclosing declaration supplies the method owner. Matching methods alone do not establish conformance.
An [empty impl on a built-in type](interface-constraints.md#explicit-implementations-on-builtins)
can register a matching `len` or `iter` operation in the contract's own module. A bare interface name
is a bound. An explicit [dynamic interface](dynamic-interface.md) such as
`dyn Reader` packages a value with its checked implementation. Use
`dyn (Reader + Writer)` to require both implementations at runtime. Distinct
components with a method name in common are a type error, regardless of
signature. Generic bounds use `T: Reader + Writer` and retain their existing
[compatibility rules](interface-constraints.md).

A [named composition](interface-constraints.md#named-composition) such as
`interface ReadWriter { Reader, Writer }` abbreviates the same contracts in
`T: ReadWriter` and `dyn ReadWriter`. List only previously declared interface
names, optionally module-qualified, with no trailing comma. Compositions
flatten nested names, ignore repeated nominal components and reject method
names shared by distinct components. Separate implementations suffice;
`impl Type: ReadWriter { ... }` registers both components in one block.

Generic nominal types use angle brackets: `struct Box<T> { value: T }` and
`enum Choice<T> { Empty, Value(T) }`. See [named types](type-declarations.md)
and [enum types](enum-types.md) for construction and inference rules.

Use named generic parameters for interface bounds, for example
`fn read<T: Reader>(value: T) { value.read() }`. Use distinct named parameters
for independently inferred arguments. See [interface constraints](interface-constraints.md).

### Standard tag constructor aliases

The standard prelude provides `some(value)`, `none()`, `ok(value)` and
`err(value)` as short constructors equivalent to `Option.Some(value)`,
`Option.None`, `Result.Ok(value)` and `Result.Err(value)`. Qualified
constructors remain available even when a short name is shadowed.
Both forms reuse the same tag representations. Use the qualified forms
when construction and matching should use the same name. Bare `Some`,
`None`, `Ok` and `Err` denote tags in patterns, not built-in constructors
in expressions. See [constructing and matching tags](pattern-matching.md#constructing-and-matching-tags).
