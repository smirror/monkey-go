# monkey-go
[![codecov](https://codecov.io/gh/smirror/monkey-go/branch/main/graph/badge.svg?token=NQRJCUX1MK)](https://codecov.io/gh/smirror/monkey-go)
[![CodeFactor](https://www.codefactor.io/repository/github/smirror/monkey-go/badge)](https://www.codefactor.io/repository/github/smirror/monkey-go)
[![CircleCI](https://dl.circleci.com/status-badge/img/gh/smirror/monkey-go/tree/main.svg?style=svg)](https://dl.circleci.com/status-badge/redirect/gh/smirror/monkey-go/tree/main)
[![CodeScene Code Health](https://codescene.io/projects/28045/status-badges/code-health)](https://codescene.io/projects/28045)
[![Actions Status](https://github.com/smirror/monkey-go/workflows/lint/badge.svg)](https://github.com/smirror/monkey-go/actions)

monkey-go(語) is meaning about "Monkey Language".
monkey-go is based on "
[Writing An Interpreter In Go](https://interpreterbook.com/)
".

## Environment
 - Go 1.27.4 or later (see `go.mod`)

## Usage

### Start REPL

```sh
go run main.go
```

```
Hello <user>! This is the Monkey programming language!
Feel free to type in commands
>>
```

Type `exit` to quit. Multi-line `for`, `while`, `if`, and function bodies are supported;
the REPL uses a `.. ` continuation prompt until the delimiters close.

### Execute a source file

```sh
go build -o monkey .
./monkey repl
./monkey run program.mk hello "two words"
./monkey check program.mk
```

```monkey
// program.mk
print(args()); // [hello, two words]
print(unwrap_or(args()[0], "")); // hello
```

Running without a subcommand still starts the REPL. `run` executes the whole
file with a fresh session; it prints only explicit program output, not the
last expression. `args()` returns a new array of strings (excluding the file
name); the REPL has no program arguments. `check` parses and expands macros
without evaluating the program. It is not a static type checker and does
not detect runtime-only errors.

Exit status: 0 on success, 1 on runtime or IO failure, 2 on invalid command
usage, syntax errors or macro-expansion errors. Program output goes to stdout;
diagnostics go to stderr with the original filename and source coordinates.

### Embed the interpreter in Go

```go
session := engine.NewSession(engine.Options{
    Stdout: os.Stdout,
    Args:   []string{"hello"},
})
result := session.Execute("example.mk", "let x = 40; x + 2")
if len(result.Diagnostics) == 0 {
    fmt.Println(result.Value.Inspect()) // 42
}
```

Import `monkey-go/engine`. The Go host receives the value and structured
diagnostics independently of output. A session retains its variables,
functions and macro definitions across calls, like the REPL. Independent
sessions have independent arguments and output streams; a nil `Stdout`
discards program output. Calls to a single session must be serialized by its
host. Parse errors prevent execution, but executed side effects and registered
macros are not rolled back after later errors. Use `engine.Check(filename,
source)` for non-evaluating checks with a fresh macro environment.

`engine` is the shared execution boundary for REPL and CLI; future VM and JIT
backends can be selected there without duplicating file loading or diagnostics.

### Run tests

```sh
go test ./...
```

The normal test run includes the native fuzz seed corpus and 100 generated
macro property cases. The macro tests use [rapid](https://github.com/flyingmutant/rapid)
to generate bounded arithmetic syntax, check its evaluation against an
independent expected value, and verify that expansion does not mutate reusable
definitions, original arguments, or sibling substitutions.

To run more generated cases without the test cache:

```sh
go test ./evaluator -run='^TestMacroReuseProperty$' -count=1 -rapid.checks=1000
```

Native fuzzing explores malformed source, integer boundaries, and collection indexing. Each command
selects one target; adjust `-fuzztime` for a longer local run:

```sh
go test ./lexer -run='^$' -fuzz='^FuzzLexer$' -fuzztime=30s -parallel=2
go test ./parser -run='^$' -fuzz='^FuzzParser$' -fuzztime=30s -parallel=2
go test ./evaluator -run='^```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
Indexing fuzz tests compare forward/reverse UTF-8 units and array indices against independent enumeration.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
```

### Integers

```monkey
let a = 10;
let b = 3;
a + b  // 13
a - b  // 7
a * b  // 30
a / b  // 3
a % b  // 1
a < b  // false
a <= b // false
a > b  // true
a >= b // true
a == b // false
a != b // true
```

Integer arithmetic uses signed 64-bit values. Division by zero and overflow
(in addition, subtraction, multiplication, division, or unary minus) return
a Monkey runtime error rather than panicking or silently wrapping. Division
truncates toward zero.

`%` computes an integer remainder using the same truncation rule as division.
A nonzero remainder has the left operand's sign: `-5 % 3` is `-2`, while
`5 % -3` is `2`. A zero divisor returns `modulo by zero`. The remainder of
`MinInt64 % -1` is safely `0`, even though `MinInt64 / -1` returns an overflow
error. These remainder rules follow the [Go integer operator specification](https://go.dev/ref/spec#Integer_operators).

`%` requires integer operands. Ordered comparisons accept integers and floats,
but reject strings, booleans, and other types. Comparisons return a Boolean and
are binary: write `a <= b && b <= c`, rather than chaining `a <= b <= c`.

### Floats

```monkey
let x = 3.14;
let y = 1.25e-3;
2 + 0.5       // 2.5
5 / 2.0       // 2.5 (5 / 2 is still integer division: 2)
1 == 1.0      // true
9007199254740993 > 9007199254740992.0 // true
```

Floats use IEEE 754 binary64 (`float64`). A decimal literal consists of digits
with a fractional part (`.` followed by digits), an exponent (`e` or `E`,
optional sign, then digits), or both. A sign before the literal is a unary
operator. `.5` and `1.` are not accepted; write `0.5` and `1.0`.

- `+`, `-`, `*`, `/` produce Float when either operand is Float; the integer
  operand is converted to binary64, which may round large integers (not all
  integers beyond 2^53 are exactly representable). Integer-only operations
  retain their existing checked int64 semantics. `%` remains integer-only.
- Equality and ordered comparisons between Integer and Float compare the exact
  represented numeric values without rounding the integer to binary64. Float
  equality is exact, not approximate (`0.1 + 0.2 != 0.3`). Both signed zeros
  compare equal; Float zero is truthy, like Integer zero.
- Decimal parsing and floating arithmetic round to nearest (ties to even).
  Literal overflow is a syntax diagnostic; non-finite arithmetic results are
  runtime errors. Division by either signed zero is an error. Subnormal values
  and underflow to signed zero are allowed. NaN and infinity are not language
  values. REPL output uses shortest round-tripping decimal notation, adding
  `.0` when needed to retain Float syntax.
- Float values are not hash keys or array indices. `range()` remains
  integer-only. Explicit conversions use the functions below.

### Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, or legacy `NULL`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Legacy internal NULL or other types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime errors, not NULL results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and the legacy NULL value are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. Builtins share the engine-independent
`object.BuiltinFunction` contract in the `builtin` package.

### Operator Precedence

Binary operators are listed from highest to lowest precedence. Operators on
the same row associate left to right, except assignment, which associates
right to left. Function calls, indexing, and unary operators bind more tightly
than these binary operators; parentheses can override the grouping.

| Operators | Meaning |
|-----------|---------|
| `*`, `/`, `%` | Multiplication, division, remainder |
| `+`, `-` | Addition, subtraction |
| `<`, `<=`, `>`, `>=` | Ordered comparisons |
| `==`, `!=` | Equality comparisons |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `=`, `+=`, `-=`, `*=`, `/=` | Assignment |

For example, `20 % 6 * 3` evaluates to `6`, and `1 + 2 <= 7 % 4` evaluates
to `true`.

### Compound assignment

```monkey
let x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy parameter
is forced once and updated locally, not in the caller. A missing binding
fails before evaluating the right-hand side. Errors and control-flow exits
prevent the final store but do not roll back earlier side effects. Index
assignment and `%=` are not part of this feature.

### Booleans

```monkey
true
false
!true  // false
true == false  // false
true != false  // true
true && false  // false
true || false  // true
```

`&&` and `||` use short-circuit evaluation: the right-hand expression is
only evaluated when needed. `&&` has higher precedence than `||`, and both
operators return a Boolean (`true` or `false`), not the original operand.

### Strings

Strings support Unicode (including multibyte characters). Double-quoted strings
decode five escapes: `\n`, `\t`, `\r`, `\\`, and `\"`.
Unknown escapes are syntax errors, not silent substitutions. Raw newlines in
quoted strings remain supported. The lexer retains the full raw source span
while the token value contains the decoded string. Equality and hash keys
operate on the decoded contents, without Unicode normalization.

```monkey
let s = "Hello, World!";
let greeting = "こんにちは";
s + " Goodbye!"  // concatenation
"こんにちは"[1]   // Some(ん)
"日🙂本"[1]       // Some(🙂)
"日🙂本"[3]       // None
"abc"[-1]         // Some(c)
"abc"[-3]         // Some(a)
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return an Option
containing a one-code-point String, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns `Some(character)`; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map lookups use the same Option contract. Array indices
also accept negative positions; hash maps treat negative integers as keys.

### String functions

```monkey
split("a,,b", ",")           // ["a", "", "b"]
split("日本🙂", "")          // ["日", "本", "🙂"]
replace("猫と猫", "猫", "犬") // "犬と犬"
trim("  text  ")             // "text"
upper("école")               // "ÉCOLE"
lower("ÉCOLE")               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `split(s, sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `split("", "")` returns an empty array.
`replace(s, old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`trim(s)` removes leading and trailing Unicode whitespace.
`upper(s)` and `lower(s)` use locale-independent simple Unicode case
mapping (Go's standard library); they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### Option values

```monkey
let ch = "日本"[1];        // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or("日本"[2], "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some` rejects the legacy NULL value; `some(none())` remains a distinct
present nested Option. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`; static
`Option<T>` checking and exhaustive pattern matching are not implemented.

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays, hashes, functions, builtins, or ranges | `true` only for the same object; contents are not compared recursively |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Legacy internal null values | The same internal null singleton compares equal |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // false
let a = [1];
let b = a;
a == b               // true
range(3) == range(3)  // false
```

### If / Else

```monkey
if (x > 5) {
    x
} else {
    0
}
```

`if` is an expression and returns a value.

### For Loops

Monkey supports one form of for loop: `for name in iterable { ... }`.
The body must be enclosed in `{}`. The iterable can be a range, an array,
or an expression that evaluates to one of them.

```monkey
for i in range(2, 10) {
    print(i);
}
// prints 2, 3, ... 9

for value in [10, 20, 30] {
    print(value);
}
```

`range(end)`, `range(start, end)`, and `range(start, end, step)` take
integer arguments. The stop value is exclusive; the default step is 1,
and step cannot be zero. Negative steps iterate downward. Ranges are
lazy and do not allocate an array.

The loop variable belongs to a loop-local scope, so an outer variable
with the same name is not overwritten. Assignments to other variables
in outer scopes still work. A loop produces `null`; `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let n = 0;
let total = 0;
while n < 5 {
    n = n + 1;
    if (n == 2) { continue; }
    total = total + n;
}
total // 13: 1 + 3 + 4 + 5
```

The condition is evaluated before the first iteration and again before each
later iteration, including after `continue`. A false initial condition skips
the body. `break` exits without another condition evaluation. Conditions use
the same truthiness as `if`: `false` and the existing null value are false;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
loop-local child scope, created once and reused across iterations, just as in
`for`. A `let` inside the body stays in that child scope: later body executions
can see it, but the condition and code after the loop cannot. Assignment to an
existing outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let total = 0;
for i in range(1, 8) {
    if (i == 2) { continue; }
    if (i == 5) { break; }
    total = total + i;
}
total // 8: 1 + 3 + 4
```

Loop control applies only within the current function. A function declared or
called inside a loop cannot use `break` or `continue` to affect its caller's
loop; it may use them in a loop of its own. Use outside a loop is a syntax
error, including code in a nested function. The evaluator also rejects invalid
control in ASTs supplied directly by a host, preserving its source location.

`break` and `continue` take no value or label. The trailing semicolon may be
omitted before a newline, a closing brace, or EOF. A control statement stops
evaluation immediately, including when it occurs inside an `if` expression
used as an argument or assignment value. `return` and errors still propagate
through loops without being consumed.

A loop's control context covers its body. Its iterable (`for`) or condition
(`while`) is outside that context. If such an expression contains control
inside an `if` block, that control belongs to an enclosing loop body, if any;
otherwise it is a syntax error.

Single-line `//` comments end at the next newline. Block comments `/* ... */`
can span lines and nest (for example, `/* outer /* inner */ outer */`).
Comment markers inside strings are literal text; quotes and `//` inside a
block comment have no special meaning. An unfinished block comment is a located
syntax diagnostic at EOF. The REPL continues reading until the comment closes.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns `null`.


```monkey
let factorial = fn(n) {
    if (n == 0) {
        1
    } else {
        n * factorial(n - 1)
    }
};
```

### Lazy function parameters (call by name)

Function arguments are evaluated left to right by default, before the function
body runs. Prefix a parameter with `lazy` to defer evaluation of its argument
until the parameter is read. Every read evaluates the expression again (call
by name, not memoized call by need). An unused argument is never evaluated.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0)  // 42

let n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // null; no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression is evaluated in its original caller environment, not
the callee's local scope, and observes changes to captured bindings. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Assigning to a lazy parameter replaces its
local binding; it does not assign back to the caller's expression.

A deferred expression has a control-flow boundary: its own `return` completes
that expression, and an escaping `break` or `continue` produces a runtime
error instead of controlling the forcing function's loops.

`lazy` is contextual: `fn(lazy x)` declares a by-name parameter, while
`fn(lazy)` declares an ordinary parameter called lazy. Builtins and macros
keep their existing semantics. Macros are expanded before runtime, including
macro calls within lazy arguments; lazy evaluation only defers execution, not
macro expansion. Unlike macro substitution, it does not rewrite caller syntax.

### Macros (experimental)

The body of a `macro` is a syntax template. Before runtime evaluation, each
macro call substitutes its argument expressions for uses of the corresponding
parameters in that template. Calls use the same `name(arguments)` syntax as
ordinary functions.

```monkey
let twice = macro(x) { x + x; };
twice(3 + 1)  // expands to ((3 + 1) + (3 + 1)), yielding 8

let reverse = macro(a, b) { b - a; };
reverse(2 + 2, 10 - 5)  // evaluates (10 - 5) - (2 + 2), yielding 1
```

Arguments are syntax, so their evaluation depends on where the template uses
them. An unused argument is neither expanded nor evaluated. An argument used
twice is evaluated twice when both occurrences run. Runtime control flow still
applies: an expression in an untaken `if` branch is not evaluated.

```monkey
let ignore = macro(unused) { 42; };
ignore(missing)  // 42; missing is never evaluated

let counter = 0;
twice(counter = counter + 1)  // 3; counter is incremented twice and ends at 2
```

Templates can contain multiple statements, `if`, `for`, and `fn`. A `return`
exits the enclosing caller function; the macro does not introduce a separate
function call boundary. Argument evaluation and control flow are independent
of the name-resolution rules below.

Loops written inside a template support `break` and `continue`. These keywords
must belong to a loop in the parsed source: a template cannot contain a bare
`break` or `continue` that relies on a loop at its eventual call site. Control
inside a caller-supplied argument passes through macro expansion and affects
the innermost loop where that argument is inserted. If a template inserts it
inside a function, it cannot cross that function's boundary to control an outer
loop.

#### Hygienic names

Names introduced by a template are private to that expansion. Argument syntax
keeps its original name-resolution context, including through nested macro
calls. Internal names do not capture caller variables or escape into the
caller's namespace:

```monkey
let temp = 10;
let addOne = macro(value) { let temp = 1; value + temp; };
addOne(temp)  // 11
temp          // still 10
```

Free names in the template resolve at the definition site. Macro declarations
are currently top-level only, so this means the runtime session's top-level
environment, followed by builtins. A caller's local variable cannot replace a
template's helper function or builtin. Values are looked up at runtime, rather
than frozen when the macro is defined:

```monkey
let offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` still updates the same template scope, while functions and loops
have their usual child scopes. None of this adds a return or loop-control
boundary. Internally, identifiers carry syntax contexts; their displayed names
and source locations are unchanged.

#### Explicit identifier parameters

Use `name: ident` when a macro should deliberately refer to or declare a name
supplied by its caller. The argument must be an identifier, not an expression
or string. It is substituted in references **and binding positions** (`let`,
function parameters, and loop variables), keeping the supplied name's context:

```monkey
let remember = macro(name: ident, value) { let name = value; name + 1; };
remember(saved, 40)  // 41
saved                // 40; explicitly declared in the caller's scope

let increment = macro(target: ident) { target = target + 1; };
let calculate = fn(local) { increment(local); local; };
calculate(7)  // 8; explicitly updates the caller's local binding
```

The annotation describes the argument's syntax, not a runtime type. Other
parameters remain ordinary expression templates. Identifier arguments are
validated even if unused; unused expression arguments remain unexpanded and
unevaluated. `ident` is not a reserved word, and function parameter declarations
do not accept this annotation. Macro parameter names must be distinct.

Macros persist between REPL inputs and are not runtime function values.
Expression-parameter substitution respects bindings introduced by `let`,
function parameters, and loop variables. Expansion performs syntax substitution
only; there is no expansion-time evaluation of arithmetic, conditions, or
helper functions.

Binding analysis follows the syntax being expanded. A declaration within an
`if` branch shadows template parameters and macro names within that branch;
neither branch is executed to decide bindings after the conditional. Runtime
bindings from earlier REPL inputs are also outside this analysis. Use distinct
names for macros and runtime values, and avoid conditionally rebinding template
parameters or macro names.

Hygiene changes the previous implicit sharing behavior: replace a template's
exported `let saved = ...` with an identifier parameter, and pass caller-local
dependencies as arguments instead of relying on free names. Ordinary
`macro(...) { ... }` definitions and calls keep their syntax.

For code using the still older `quote` / `unquote` macro syntax, remove the
wrappers when migrating a template:

```monkey
// Before: obsolete syntax
let twice = macro(x) { quote(unquote(x) + unquote(x)); };

// After
let twice = macro(x) { x + x; };
```

`quote` and `unquote` no longer have special behavior. They are ordinary
identifiers and can be used as names for user-defined functions.

Incorrect argument counts, non-identifier arguments for `: ident` parameters,
and the 32-level nested expansion limit produce macro expansion errors.
Errors in the expanded body, such as division by zero,
are runtime errors. Both use the REPL diagnostic stream, and the REPL can
accept another submission afterward. Template nodes retain the definition's
source locations, substituted arguments retain their caller's source, and
runtime diagnostics include the macro call site. Expansion does not overwrite
the locations in a reusable definition.

For embedding, `evaluator.ExpandMacros` still returns `(ast.Node, error)`.
An `*evaluator.MacroExpansionError` exposes `Diagnostic()` with kind `macro`,
while its `Error()` method preserves the message-only form.

### Return

```monkey
let earlyReturn = fn(x) {
    if (x > 10) {
        return x;
    }
    x * 2
};
```

### Arrays

```monkey
let a = [1, 2, 3, "four", true];
a[0]    // Some(1)
a[-1]   // Some(true)
a[3]    // Some(four)
a[5]    // None
unwrap_or(a[0], 0) // 1
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // Some(value)
h[1]      // Some(one)
h[true]   // Some(yes)
h["missing"] // None
unwrap_or(h["key"], "") // "value"
```

Array subscripting, hash lookup, `first` and `last` always return an
Option, even when the value exists. Array indices accept the same
`[-len(a), len(a))` range as string indices and take O(1) time.
A negative integer hash key is just a key, not a position.
Non-Integer array indices and unhashable map keys are runtime diagnostics.
An explicitly stored None is a present payload: `[none()][0]` is Some(None),
while `[][0]` is None. For-in still iterates raw elements, not Options.

This is a breaking change from legacy direct-value lookups. Use
`is_some(a[i])` to test presence or `unwrap_or(a[i], fallback)` to obtain
a value. For nested indexing, handle each level explicitly, for example
`unwrap_or([[42]][0], [])[0]` returns Some(42). No automatic unwrapping
or truthiness-based presence check is added.

During the staged NULL migration, existing code or host-created containers
may still contain a legacy NULL. Looking up such a present payload reports
a diagnostic rather than manufacturing Some(NULL) or falsely returning None.
Use an explicit `none()` if absence is intentional. This transitional
boundary does not change array/hash construction, iteration or push.
`rest` returns a new array with the first element removed; empty and singleton
inputs both return an empty array.

### Built-in Functions

| Function | Description |
|----------|-------------|
| `type(value)` | Runtime type name as a string |
| `int(value)` / `float(value)` / `string(value)` | Explicit checked scalar conversions |
| `len(s)` | Length of string (Unicode-aware) or array |
| `split(s, sep)` | Split a string into an array of strings |
| `replace(s, old, new)` | Replace all non-overlapping matches |
| `trim(s)` | Trim surrounding Unicode whitespace |
| `upper(s)` / `lower(s)` | Simple Unicode case conversion |
| `some(value)` / `none()` | Construct an Option |
| `is_some(option)` | Test whether a value is present |
| `unwrap_or(option, fallback)` | Return the contained value or explicit fallback |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `print(...)` | Print values to the session's output stream |
| `args()` | Return the source file's command-line arguments as strings |
| `range(...)` | Lazy numeric range: `range(end)`, `range(start, end)`, or `range(start, end, step)` |

```monkey
let arr = [1, 2, 3];
len(arr)        // 3
first(arr)      // Some(1)
last(arr)       // Some(3)
first([])       // None
rest(arr)       // [2, 3]
rest([])        // []
push(arr, 4)    // [1, 2, 3, 4]

len("hello")    // 5
len("こんにちは")  // 5

print("Hello!", 42, true)
```

## Null compatibility and planned types

### Current interpreter behavior

There is no `null` literal or keyword; `null` remains an ordinary identifier.
The interpreter still returns a legacy internal null value for empty function
or block bodies, a false `if` without `else`, completed loops, and `print`.
Array/string indexing, missing hash keys, and empty `first` / `last` now
return explicit Options. `rest([])` and `rest([x])` return empty arrays.
Functions with no explicit `return` still return their last evaluated value.

This legacy value can be stored and passed to functions, but cannot be a hash
key. It compares equal to other internal null results, and unequal to every
other type. It and `false` are falsey; `0`, empty strings, and empty collections
are truthy. The REPL displays it as `null`. Runtime errors still propagate
immediately as diagnostics. These behaviors remain compatible during migration.

### Target design and staged migration

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
is non-null ordinary values: `Option<T>` represents absence, `Unit` represents
no meaningful result, and `Result<T, E>` represents a recoverable failure.
The runtime Option representation, string/array/hash lookup, and first/last
are implemented.
Unit, Result, static type checking and the remaining legacy NULL migrations
are **not implemented yet**.

| Current behavior | Target or decision for a follow-up task |
|------------------|-----------------------------------------|
| Empty bodies, `print`, completed loops | `Unit`; define its display and use in conditions |
| Empty `first` / `last`, missing hash keys | Option; present values are wrapped, missing values are None (#241) |
| Out-of-bounds indexing | String and array indexing return None; negative indices count from the end (#241) |
| `if` without `else` | Decide statement/`Unit` behavior versus value-returning expressions that require `else` or return `Option<T>` |
| `rest([])` | Returns an empty array (#241) |
| Runtime errors | Separate recoverable `Result` values from terminating diagnostics in [#210](https://github.com/smirror/monkey-go/issues/210) |

First, equality and the existing compatibility rules are fixed. Follow-up work
will introduce the runtime types and explicit handling one step at a time, with
migration examples and conformance tests for each changed API. A later static
checking stage must address types, exhaustive branching, and unhandled failures;
runtime `Option` / `Result` values alone do not prevent handling mistakes before
execution. The shared specification and conformance suite are tracked in
[#211](https://github.com/smirror/monkey-go/issues/211) and
[#212](https://github.com/smirror/monkey-go/issues/212).

## Source Locations

Tokens and parsed AST nodes retain a `token.Span` with a source name, the original
source text, and a half-open range `[Start, End)`. `Offset` is a zero-based UTF-8
byte offset; `Line` and `Column` are one-based, and columns count Unicode runes
(including a tab as one column). CRLF counts as one newline; lone CR and LF also
start a new line. EOF has a stable, zero-width span.

Use `lexer.NewWithFilename(filename, input)` to name a source; `lexer.New(input)`
remains available with an unnamed source. `Parser.Diagnostics()` returns syntax
errors with spans, while `Parser.Errors()` preserves the message-only API.
Unterminated strings and illegal characters are diagnosed instead of being
accepted or silently ending the input.

`ast.Node.Span()` covers the parsed expression or statement, including its
grouping/closing delimiters and a trailing semicolon when present. The node's
`Token.Span` still identifies its own literal, keyword, or operator. Sources are
immutable snapshots shared by nodes, so an earlier REPL definition keeps its
original text when later submissions are parsed. Manually constructed AST nodes
have an unknown (zero) span unless one is attached with `ast.SetSpan`.

## Diagnostics

Parser and runtime errors carry a kind, message, source span, and (for runtime
errors) the entered user-function call sites. `Parser.Errors()` and
`object.Error.Message`/`Inspect()` retain their message-only APIs. Use
`Parser.Diagnostics()` or `object.Error.Diagnostic()` for structured information,
and `diagnostic.Format` / `diagnostic.Write` to render it.

The command-line REPL writes diagnostics to stderr, and prompts/results to
stdout. `repl.Start(in, out)` retains combined output for compatibility;
`repl.StartWithErrorWriter(in, out, errOut)` separates diagnostics. The `print`
builtin uses the session's output writer in CLI, REPL and embedded execution.
Program input and a shared input-stream contract are tracked in #208.

Each complete REPL submission has a source name such as `<repl:1>`. A function
keeps the source that defined it, even when it is called by a later submission:

```text
>> let divide = fn(x) {
..   10 / x
.. };
fn(x){
(10 / x)
}
>> divide(0)
<repl:1>:2:6: runtime error: division by zero
  |   10 / x
  |      ^
  at divide (<repl:2>:1:1)
```

Frames run from the innermost call outward. Calls whose callee or arguments
failed before entry, calls with the wrong arity, and builtins do not add a user
function frame. The original error location is never replaced by an outer
statement's location. Syntax/runtime errors allow the REPL to continue;
input/output failures stop the session. Unfinished input at EOF is diagnosed by
the parser with its source location.

Locations use rune columns. ASCII source lines use a caret underline. Lines
containing non-ASCII text mark the offending range inline with `⟦` and `⟧`, for
example `"日本" ⟦+⟧ 1`. This works independently of terminal widths, including
emoji and combining sequences, and needs no external Unicode-width library.
An empty `⟦⟧` marks a zero-width position such as EOF. Tabs render as four spaces
and control characters are escaped. Multi-line ranges show their first line.
Hand-built ASTs without positions still produce message-only diagnostics.

The interpreter uses only the Go standard library. Tests additionally use rapid
for structured syntax generation and automatic shrinking of failing property
cases. Prefer the standard library and justify any future external module by a
concrete need.

## Feature
- [x] Unicode support
- [x] for-in loops
- [x] while loops
- [x] Syntax-template macros (`macro`, with ordinary call syntax)
- [x] logical operators

## Roadmap

### High Priority
- [x] Single-line comments (`//`)
- [x] Block comments (`/* */`)
- [x] Float type
- [x] Logical operators (`&&`, `||`)
- [x] Comparison operators (`<=`, `>=`)
- [x] Modulo operator (`%`)
- [x] `for-in` loops
- [x] `break` / `continue` within loops
- [x] `while` loops
- [x] Variable reassignment (`x = 10`)
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [ ] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`) with Option

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [ ] File I/O
- [ ] Explicit error handling (`Result`; migration tracked in #210)
- [ ] import / module system
- [ ] Standard input (`input()`)

# Reference

## main text

- [Writing An Interpreter In Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System For Monkey](https://interpreterbook.com/lost/)
- [Writing A Compiler In Go](https://compilerbook.com/)
- [monkey.org](https://monkeylang.org/)
- [official-code](https://interpreterbook.com/waiig_code_1.7.zip)

## subtext
- [kitasuke/monkey-go](https://github.com/kitasuke/monkey-go)
- [geovanisouza92/geo](https://github.com/geovanisouza92/geo)
- [skx/monkey](https://github.com/skx/monkey)
- [goby-lang/goby](https://github.com/goby-lang/goby)
- [prologic/monkey-lang](https://git.mills.io/prologic/monkey-lang)
- [newenclave/mico](https://github.com/newenclave/mico)
- [oldjun/pi](https://github.com/oldjun/pi)
- [ghost-language/ghost](https://github.com/ghost-language/ghost)
- [chrispine/crisp](https://github.com/chrispine/crisp)
- [langur](https://langurlang.org/)
- `*`[ludwigLanguage/ludwig](https://github.com/ludwigLanguage/ludwig)
- `*`[Flipez/rocket-lang](https://github.com/Flipez/rocket-lang)

`*` mean to be careful with license what uncertain or rigid.
 -fuzz='^FuzzIntegerArithmetic```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
```

### Integers

```monkey
let a = 10;
let b = 3;
a + b  // 13
a - b  // 7
a * b  // 30
a / b  // 3
a % b  // 1
a < b  // false
a <= b // false
a > b  // true
a >= b // true
a == b // false
a != b // true
```

Integer arithmetic uses signed 64-bit values. Division by zero and overflow
(in addition, subtraction, multiplication, division, or unary minus) return
a Monkey runtime error rather than panicking or silently wrapping. Division
truncates toward zero.

`%` computes an integer remainder using the same truncation rule as division.
A nonzero remainder has the left operand's sign: `-5 % 3` is `-2`, while
`5 % -3` is `2`. A zero divisor returns `modulo by zero`. The remainder of
`MinInt64 % -1` is safely `0`, even though `MinInt64 / -1` returns an overflow
error. These remainder rules follow the [Go integer operator specification](https://go.dev/ref/spec#Integer_operators).

`%` requires integer operands. Ordered comparisons accept integers and floats,
but reject strings, booleans, and other types. Comparisons return a Boolean and
are binary: write `a <= b && b <= c`, rather than chaining `a <= b <= c`.

### Floats

```monkey
let x = 3.14;
let y = 1.25e-3;
2 + 0.5       // 2.5
5 / 2.0       // 2.5 (5 / 2 is still integer division: 2)
1 == 1.0      // true
9007199254740993 > 9007199254740992.0 // true
```

Floats use IEEE 754 binary64 (`float64`). A decimal literal consists of digits
with a fractional part (`.` followed by digits), an exponent (`e` or `E`,
optional sign, then digits), or both. A sign before the literal is a unary
operator. `.5` and `1.` are not accepted; write `0.5` and `1.0`.

- `+`, `-`, `*`, `/` produce Float when either operand is Float; the integer
  operand is converted to binary64, which may round large integers (not all
  integers beyond 2^53 are exactly representable). Integer-only operations
  retain their existing checked int64 semantics. `%` remains integer-only.
- Equality and ordered comparisons between Integer and Float compare the exact
  represented numeric values without rounding the integer to binary64. Float
  equality is exact, not approximate (`0.1 + 0.2 != 0.3`). Both signed zeros
  compare equal; Float zero is truthy, like Integer zero.
- Decimal parsing and floating arithmetic round to nearest (ties to even).
  Literal overflow is a syntax diagnostic; non-finite arithmetic results are
  runtime errors. Division by either signed zero is an error. Subnormal values
  and underflow to signed zero are allowed. NaN and infinity are not language
  values. REPL output uses shortest round-tripping decimal notation, adding
  `.0` when needed to retain Float syntax.
- Float values are not hash keys or array indices. `range()` remains
  integer-only. Explicit conversions use the functions below.

### Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, or legacy `NULL`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Legacy internal NULL or other types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime errors, not NULL results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and the legacy NULL value are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. Builtins share the engine-independent
`object.BuiltinFunction` contract in the `builtin` package.

### Operator Precedence

Binary operators are listed from highest to lowest precedence. Operators on
the same row associate left to right, except assignment, which associates
right to left. Function calls, indexing, and unary operators bind more tightly
than these binary operators; parentheses can override the grouping.

| Operators | Meaning |
|-----------|---------|
| `*`, `/`, `%` | Multiplication, division, remainder |
| `+`, `-` | Addition, subtraction |
| `<`, `<=`, `>`, `>=` | Ordered comparisons |
| `==`, `!=` | Equality comparisons |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `=`, `+=`, `-=`, `*=`, `/=` | Assignment |

For example, `20 % 6 * 3` evaluates to `6`, and `1 + 2 <= 7 % 4` evaluates
to `true`.

### Compound assignment

```monkey
let x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy parameter
is forced once and updated locally, not in the caller. A missing binding
fails before evaluating the right-hand side. Errors and control-flow exits
prevent the final store but do not roll back earlier side effects. Index
assignment and `%=` are not part of this feature.

### Booleans

```monkey
true
false
!true  // false
true == false  // false
true != false  // true
true && false  // false
true || false  // true
```

`&&` and `||` use short-circuit evaluation: the right-hand expression is
only evaluated when needed. `&&` has higher precedence than `||`, and both
operators return a Boolean (`true` or `false`), not the original operand.

### Strings

Strings support Unicode (including multibyte characters). Double-quoted strings
decode five escapes: `\n`, `\t`, `\r`, `\\`, and `\"`.
Unknown escapes are syntax errors, not silent substitutions. Raw newlines in
quoted strings remain supported. The lexer retains the full raw source span
while the token value contains the decoded string. Equality and hash keys
operate on the decoded contents, without Unicode normalization.

```monkey
let s = "Hello, World!";
let greeting = "こんにちは";
s + " Goodbye!"  // concatenation
"こんにちは"[1]   // Some(ん)
"日🙂本"[1]       // Some(🙂)
"日🙂本"[3]       // None
"abc"[-1]         // Some(c)
"abc"[-3]         // Some(a)
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return an Option
containing a one-code-point String, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns `Some(character)`; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map lookups use the same Option contract. Array indices
also accept negative positions; hash maps treat negative integers as keys.

### String functions

```monkey
split("a,,b", ",")           // ["a", "", "b"]
split("日本🙂", "")          // ["日", "本", "🙂"]
replace("猫と猫", "猫", "犬") // "犬と犬"
trim("  text  ")             // "text"
upper("école")               // "ÉCOLE"
lower("ÉCOLE")               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `split(s, sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `split("", "")` returns an empty array.
`replace(s, old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`trim(s)` removes leading and trailing Unicode whitespace.
`upper(s)` and `lower(s)` use locale-independent simple Unicode case
mapping (Go's standard library); they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### Option values

```monkey
let ch = "日本"[1];        // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or("日本"[2], "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some` rejects the legacy NULL value; `some(none())` remains a distinct
present nested Option. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`; static
`Option<T>` checking and exhaustive pattern matching are not implemented.

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays, hashes, functions, builtins, or ranges | `true` only for the same object; contents are not compared recursively |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Legacy internal null values | The same internal null singleton compares equal |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // false
let a = [1];
let b = a;
a == b               // true
range(3) == range(3)  // false
```

### If / Else

```monkey
if (x > 5) {
    x
} else {
    0
}
```

`if` is an expression and returns a value.

### For Loops

Monkey supports one form of for loop: `for name in iterable { ... }`.
The body must be enclosed in `{}`. The iterable can be a range, an array,
or an expression that evaluates to one of them.

```monkey
for i in range(2, 10) {
    print(i);
}
// prints 2, 3, ... 9

for value in [10, 20, 30] {
    print(value);
}
```

`range(end)`, `range(start, end)`, and `range(start, end, step)` take
integer arguments. The stop value is exclusive; the default step is 1,
and step cannot be zero. Negative steps iterate downward. Ranges are
lazy and do not allocate an array.

The loop variable belongs to a loop-local scope, so an outer variable
with the same name is not overwritten. Assignments to other variables
in outer scopes still work. A loop produces `null`; `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let n = 0;
let total = 0;
while n < 5 {
    n = n + 1;
    if (n == 2) { continue; }
    total = total + n;
}
total // 13: 1 + 3 + 4 + 5
```

The condition is evaluated before the first iteration and again before each
later iteration, including after `continue`. A false initial condition skips
the body. `break` exits without another condition evaluation. Conditions use
the same truthiness as `if`: `false` and the existing null value are false;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
loop-local child scope, created once and reused across iterations, just as in
`for`. A `let` inside the body stays in that child scope: later body executions
can see it, but the condition and code after the loop cannot. Assignment to an
existing outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let total = 0;
for i in range(1, 8) {
    if (i == 2) { continue; }
    if (i == 5) { break; }
    total = total + i;
}
total // 8: 1 + 3 + 4
```

Loop control applies only within the current function. A function declared or
called inside a loop cannot use `break` or `continue` to affect its caller's
loop; it may use them in a loop of its own. Use outside a loop is a syntax
error, including code in a nested function. The evaluator also rejects invalid
control in ASTs supplied directly by a host, preserving its source location.

`break` and `continue` take no value or label. The trailing semicolon may be
omitted before a newline, a closing brace, or EOF. A control statement stops
evaluation immediately, including when it occurs inside an `if` expression
used as an argument or assignment value. `return` and errors still propagate
through loops without being consumed.

A loop's control context covers its body. Its iterable (`for`) or condition
(`while`) is outside that context. If such an expression contains control
inside an `if` block, that control belongs to an enclosing loop body, if any;
otherwise it is a syntax error.

Single-line `//` comments end at the next newline. Block comments `/* ... */`
can span lines and nest (for example, `/* outer /* inner */ outer */`).
Comment markers inside strings are literal text; quotes and `//` inside a
block comment have no special meaning. An unfinished block comment is a located
syntax diagnostic at EOF. The REPL continues reading until the comment closes.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns `null`.


```monkey
let factorial = fn(n) {
    if (n == 0) {
        1
    } else {
        n * factorial(n - 1)
    }
};
```

### Lazy function parameters (call by name)

Function arguments are evaluated left to right by default, before the function
body runs. Prefix a parameter with `lazy` to defer evaluation of its argument
until the parameter is read. Every read evaluates the expression again (call
by name, not memoized call by need). An unused argument is never evaluated.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0)  // 42

let n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // null; no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression is evaluated in its original caller environment, not
the callee's local scope, and observes changes to captured bindings. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Assigning to a lazy parameter replaces its
local binding; it does not assign back to the caller's expression.

A deferred expression has a control-flow boundary: its own `return` completes
that expression, and an escaping `break` or `continue` produces a runtime
error instead of controlling the forcing function's loops.

`lazy` is contextual: `fn(lazy x)` declares a by-name parameter, while
`fn(lazy)` declares an ordinary parameter called lazy. Builtins and macros
keep their existing semantics. Macros are expanded before runtime, including
macro calls within lazy arguments; lazy evaluation only defers execution, not
macro expansion. Unlike macro substitution, it does not rewrite caller syntax.

### Macros (experimental)

The body of a `macro` is a syntax template. Before runtime evaluation, each
macro call substitutes its argument expressions for uses of the corresponding
parameters in that template. Calls use the same `name(arguments)` syntax as
ordinary functions.

```monkey
let twice = macro(x) { x + x; };
twice(3 + 1)  // expands to ((3 + 1) + (3 + 1)), yielding 8

let reverse = macro(a, b) { b - a; };
reverse(2 + 2, 10 - 5)  // evaluates (10 - 5) - (2 + 2), yielding 1
```

Arguments are syntax, so their evaluation depends on where the template uses
them. An unused argument is neither expanded nor evaluated. An argument used
twice is evaluated twice when both occurrences run. Runtime control flow still
applies: an expression in an untaken `if` branch is not evaluated.

```monkey
let ignore = macro(unused) { 42; };
ignore(missing)  // 42; missing is never evaluated

let counter = 0;
twice(counter = counter + 1)  // 3; counter is incremented twice and ends at 2
```

Templates can contain multiple statements, `if`, `for`, and `fn`. A `return`
exits the enclosing caller function; the macro does not introduce a separate
function call boundary. Argument evaluation and control flow are independent
of the name-resolution rules below.

Loops written inside a template support `break` and `continue`. These keywords
must belong to a loop in the parsed source: a template cannot contain a bare
`break` or `continue` that relies on a loop at its eventual call site. Control
inside a caller-supplied argument passes through macro expansion and affects
the innermost loop where that argument is inserted. If a template inserts it
inside a function, it cannot cross that function's boundary to control an outer
loop.

#### Hygienic names

Names introduced by a template are private to that expansion. Argument syntax
keeps its original name-resolution context, including through nested macro
calls. Internal names do not capture caller variables or escape into the
caller's namespace:

```monkey
let temp = 10;
let addOne = macro(value) { let temp = 1; value + temp; };
addOne(temp)  // 11
temp          // still 10
```

Free names in the template resolve at the definition site. Macro declarations
are currently top-level only, so this means the runtime session's top-level
environment, followed by builtins. A caller's local variable cannot replace a
template's helper function or builtin. Values are looked up at runtime, rather
than frozen when the macro is defined:

```monkey
let offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` still updates the same template scope, while functions and loops
have their usual child scopes. None of this adds a return or loop-control
boundary. Internally, identifiers carry syntax contexts; their displayed names
and source locations are unchanged.

#### Explicit identifier parameters

Use `name: ident` when a macro should deliberately refer to or declare a name
supplied by its caller. The argument must be an identifier, not an expression
or string. It is substituted in references **and binding positions** (`let`,
function parameters, and loop variables), keeping the supplied name's context:

```monkey
let remember = macro(name: ident, value) { let name = value; name + 1; };
remember(saved, 40)  // 41
saved                // 40; explicitly declared in the caller's scope

let increment = macro(target: ident) { target = target + 1; };
let calculate = fn(local) { increment(local); local; };
calculate(7)  // 8; explicitly updates the caller's local binding
```

The annotation describes the argument's syntax, not a runtime type. Other
parameters remain ordinary expression templates. Identifier arguments are
validated even if unused; unused expression arguments remain unexpanded and
unevaluated. `ident` is not a reserved word, and function parameter declarations
do not accept this annotation. Macro parameter names must be distinct.

Macros persist between REPL inputs and are not runtime function values.
Expression-parameter substitution respects bindings introduced by `let`,
function parameters, and loop variables. Expansion performs syntax substitution
only; there is no expansion-time evaluation of arithmetic, conditions, or
helper functions.

Binding analysis follows the syntax being expanded. A declaration within an
`if` branch shadows template parameters and macro names within that branch;
neither branch is executed to decide bindings after the conditional. Runtime
bindings from earlier REPL inputs are also outside this analysis. Use distinct
names for macros and runtime values, and avoid conditionally rebinding template
parameters or macro names.

Hygiene changes the previous implicit sharing behavior: replace a template's
exported `let saved = ...` with an identifier parameter, and pass caller-local
dependencies as arguments instead of relying on free names. Ordinary
`macro(...) { ... }` definitions and calls keep their syntax.

For code using the still older `quote` / `unquote` macro syntax, remove the
wrappers when migrating a template:

```monkey
// Before: obsolete syntax
let twice = macro(x) { quote(unquote(x) + unquote(x)); };

// After
let twice = macro(x) { x + x; };
```

`quote` and `unquote` no longer have special behavior. They are ordinary
identifiers and can be used as names for user-defined functions.

Incorrect argument counts, non-identifier arguments for `: ident` parameters,
and the 32-level nested expansion limit produce macro expansion errors.
Errors in the expanded body, such as division by zero,
are runtime errors. Both use the REPL diagnostic stream, and the REPL can
accept another submission afterward. Template nodes retain the definition's
source locations, substituted arguments retain their caller's source, and
runtime diagnostics include the macro call site. Expansion does not overwrite
the locations in a reusable definition.

For embedding, `evaluator.ExpandMacros` still returns `(ast.Node, error)`.
An `*evaluator.MacroExpansionError` exposes `Diagnostic()` with kind `macro`,
while its `Error()` method preserves the message-only form.

### Return

```monkey
let earlyReturn = fn(x) {
    if (x > 10) {
        return x;
    }
    x * 2
};
```

### Arrays

```monkey
let a = [1, 2, 3, "four", true];
a[0]    // Some(1)
a[-1]   // Some(true)
a[3]    // Some(four)
a[5]    // None
unwrap_or(a[0], 0) // 1
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // Some(value)
h[1]      // Some(one)
h[true]   // Some(yes)
h["missing"] // None
unwrap_or(h["key"], "") // "value"
```

Array subscripting, hash lookup, `first` and `last` always return an
Option, even when the value exists. Array indices accept the same
`[-len(a), len(a))` range as string indices and take O(1) time.
A negative integer hash key is just a key, not a position.
Non-Integer array indices and unhashable map keys are runtime diagnostics.
An explicitly stored None is a present payload: `[none()][0]` is Some(None),
while `[][0]` is None. For-in still iterates raw elements, not Options.

This is a breaking change from legacy direct-value lookups. Use
`is_some(a[i])` to test presence or `unwrap_or(a[i], fallback)` to obtain
a value. For nested indexing, handle each level explicitly, for example
`unwrap_or([[42]][0], [])[0]` returns Some(42). No automatic unwrapping
or truthiness-based presence check is added.

During the staged NULL migration, existing code or host-created containers
may still contain a legacy NULL. Looking up such a present payload reports
a diagnostic rather than manufacturing Some(NULL) or falsely returning None.
Use an explicit `none()` if absence is intentional. This transitional
boundary does not change array/hash construction, iteration or push.
`rest` returns a new array with the first element removed; empty and singleton
inputs both return an empty array.

### Built-in Functions

| Function | Description |
|----------|-------------|
| `type(value)` | Runtime type name as a string |
| `int(value)` / `float(value)` / `string(value)` | Explicit checked scalar conversions |
| `len(s)` | Length of string (Unicode-aware) or array |
| `split(s, sep)` | Split a string into an array of strings |
| `replace(s, old, new)` | Replace all non-overlapping matches |
| `trim(s)` | Trim surrounding Unicode whitespace |
| `upper(s)` / `lower(s)` | Simple Unicode case conversion |
| `some(value)` / `none()` | Construct an Option |
| `is_some(option)` | Test whether a value is present |
| `unwrap_or(option, fallback)` | Return the contained value or explicit fallback |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `print(...)` | Print values to the session's output stream |
| `args()` | Return the source file's command-line arguments as strings |
| `range(...)` | Lazy numeric range: `range(end)`, `range(start, end)`, or `range(start, end, step)` |

```monkey
let arr = [1, 2, 3];
len(arr)        // 3
first(arr)      // Some(1)
last(arr)       // Some(3)
first([])       // None
rest(arr)       // [2, 3]
rest([])        // []
push(arr, 4)    // [1, 2, 3, 4]

len("hello")    // 5
len("こんにちは")  // 5

print("Hello!", 42, true)
```

## Null compatibility and planned types

### Current interpreter behavior

There is no `null` literal or keyword; `null` remains an ordinary identifier.
The interpreter still returns a legacy internal null value for empty function
or block bodies, a false `if` without `else`, completed loops, and `print`.
Array/string indexing, missing hash keys, and empty `first` / `last` now
return explicit Options. `rest([])` and `rest([x])` return empty arrays.
Functions with no explicit `return` still return their last evaluated value.

This legacy value can be stored and passed to functions, but cannot be a hash
key. It compares equal to other internal null results, and unequal to every
other type. It and `false` are falsey; `0`, empty strings, and empty collections
are truthy. The REPL displays it as `null`. Runtime errors still propagate
immediately as diagnostics. These behaviors remain compatible during migration.

### Target design and staged migration

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
is non-null ordinary values: `Option<T>` represents absence, `Unit` represents
no meaningful result, and `Result<T, E>` represents a recoverable failure.
The runtime Option representation, string/array/hash lookup, and first/last
are implemented.
Unit, Result, static type checking and the remaining legacy NULL migrations
are **not implemented yet**.

| Current behavior | Target or decision for a follow-up task |
|------------------|-----------------------------------------|
| Empty bodies, `print`, completed loops | `Unit`; define its display and use in conditions |
| Empty `first` / `last`, missing hash keys | Option; present values are wrapped, missing values are None (#241) |
| Out-of-bounds indexing | String and array indexing return None; negative indices count from the end (#241) |
| `if` without `else` | Decide statement/`Unit` behavior versus value-returning expressions that require `else` or return `Option<T>` |
| `rest([])` | Returns an empty array (#241) |
| Runtime errors | Separate recoverable `Result` values from terminating diagnostics in [#210](https://github.com/smirror/monkey-go/issues/210) |

First, equality and the existing compatibility rules are fixed. Follow-up work
will introduce the runtime types and explicit handling one step at a time, with
migration examples and conformance tests for each changed API. A later static
checking stage must address types, exhaustive branching, and unhandled failures;
runtime `Option` / `Result` values alone do not prevent handling mistakes before
execution. The shared specification and conformance suite are tracked in
[#211](https://github.com/smirror/monkey-go/issues/211) and
[#212](https://github.com/smirror/monkey-go/issues/212).

## Source Locations

Tokens and parsed AST nodes retain a `token.Span` with a source name, the original
source text, and a half-open range `[Start, End)`. `Offset` is a zero-based UTF-8
byte offset; `Line` and `Column` are one-based, and columns count Unicode runes
(including a tab as one column). CRLF counts as one newline; lone CR and LF also
start a new line. EOF has a stable, zero-width span.

Use `lexer.NewWithFilename(filename, input)` to name a source; `lexer.New(input)`
remains available with an unnamed source. `Parser.Diagnostics()` returns syntax
errors with spans, while `Parser.Errors()` preserves the message-only API.
Unterminated strings and illegal characters are diagnosed instead of being
accepted or silently ending the input.

`ast.Node.Span()` covers the parsed expression or statement, including its
grouping/closing delimiters and a trailing semicolon when present. The node's
`Token.Span` still identifies its own literal, keyword, or operator. Sources are
immutable snapshots shared by nodes, so an earlier REPL definition keeps its
original text when later submissions are parsed. Manually constructed AST nodes
have an unknown (zero) span unless one is attached with `ast.SetSpan`.

## Diagnostics

Parser and runtime errors carry a kind, message, source span, and (for runtime
errors) the entered user-function call sites. `Parser.Errors()` and
`object.Error.Message`/`Inspect()` retain their message-only APIs. Use
`Parser.Diagnostics()` or `object.Error.Diagnostic()` for structured information,
and `diagnostic.Format` / `diagnostic.Write` to render it.

The command-line REPL writes diagnostics to stderr, and prompts/results to
stdout. `repl.Start(in, out)` retains combined output for compatibility;
`repl.StartWithErrorWriter(in, out, errOut)` separates diagnostics. The `print`
builtin uses the session's output writer in CLI, REPL and embedded execution.
Program input and a shared input-stream contract are tracked in #208.

Each complete REPL submission has a source name such as `<repl:1>`. A function
keeps the source that defined it, even when it is called by a later submission:

```text
>> let divide = fn(x) {
..   10 / x
.. };
fn(x){
(10 / x)
}
>> divide(0)
<repl:1>:2:6: runtime error: division by zero
  |   10 / x
  |      ^
  at divide (<repl:2>:1:1)
```

Frames run from the innermost call outward. Calls whose callee or arguments
failed before entry, calls with the wrong arity, and builtins do not add a user
function frame. The original error location is never replaced by an outer
statement's location. Syntax/runtime errors allow the REPL to continue;
input/output failures stop the session. Unfinished input at EOF is diagnosed by
the parser with its source location.

Locations use rune columns. ASCII source lines use a caret underline. Lines
containing non-ASCII text mark the offending range inline with `⟦` and `⟧`, for
example `"日本" ⟦+⟧ 1`. This works independently of terminal widths, including
emoji and combining sequences, and needs no external Unicode-width library.
An empty `⟦⟧` marks a zero-width position such as EOF. Tabs render as four spaces
and control characters are escaped. Multi-line ranges show their first line.
Hand-built ASTs without positions still produce message-only diagnostics.

The interpreter uses only the Go standard library. Tests additionally use rapid
for structured syntax generation and automatic shrinking of failing property
cases. Prefer the standard library and justify any future external module by a
concrete need.

## Feature
- [x] Unicode support
- [x] for-in loops
- [x] while loops
- [x] Syntax-template macros (`macro`, with ordinary call syntax)
- [x] logical operators

## Roadmap

### High Priority
- [x] Single-line comments (`//`)
- [x] Block comments (`/* */`)
- [x] Float type
- [x] Logical operators (`&&`, `||`)
- [x] Comparison operators (`<=`, `>=`)
- [x] Modulo operator (`%`)
- [x] `for-in` loops
- [x] `break` / `continue` within loops
- [x] `while` loops
- [x] Variable reassignment (`x = 10`)
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [ ] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`) with Option

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [ ] File I/O
- [ ] Explicit error handling (`Result`; migration tracked in #210)
- [ ] import / module system
- [ ] Standard input (`input()`)

# Reference

## main text

- [Writing An Interpreter In Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System For Monkey](https://interpreterbook.com/lost/)
- [Writing A Compiler In Go](https://compilerbook.com/)
- [monkey.org](https://monkeylang.org/)
- [official-code](https://interpreterbook.com/waiig_code_1.7.zip)

## subtext
- [kitasuke/monkey-go](https://github.com/kitasuke/monkey-go)
- [geovanisouza92/geo](https://github.com/geovanisouza92/geo)
- [skx/monkey](https://github.com/skx/monkey)
- [goby-lang/goby](https://github.com/goby-lang/goby)
- [prologic/monkey-lang](https://git.mills.io/prologic/monkey-lang)
- [newenclave/mico](https://github.com/newenclave/mico)
- [oldjun/pi](https://github.com/oldjun/pi)
- [ghost-language/ghost](https://github.com/ghost-language/ghost)
- [chrispine/crisp](https://github.com/chrispine/crisp)
- [langur](https://langurlang.org/)
- `*`[ludwigLanguage/ludwig](https://github.com/ludwigLanguage/ludwig)
- `*`[Flipez/rocket-lang](https://github.com/Flipez/rocket-lang)

`*` mean to be careful with license what uncertain or rigid.
 -fuzztime=30s -parallel=2
go test ./builtin -run='^```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
```

### Integers

```monkey
let a = 10;
let b = 3;
a + b  // 13
a - b  // 7
a * b  // 30
a / b  // 3
a % b  // 1
a < b  // false
a <= b // false
a > b  // true
a >= b // true
a == b // false
a != b // true
```

Integer arithmetic uses signed 64-bit values. Division by zero and overflow
(in addition, subtraction, multiplication, division, or unary minus) return
a Monkey runtime error rather than panicking or silently wrapping. Division
truncates toward zero.

`%` computes an integer remainder using the same truncation rule as division.
A nonzero remainder has the left operand's sign: `-5 % 3` is `-2`, while
`5 % -3` is `2`. A zero divisor returns `modulo by zero`. The remainder of
`MinInt64 % -1` is safely `0`, even though `MinInt64 / -1` returns an overflow
error. These remainder rules follow the [Go integer operator specification](https://go.dev/ref/spec#Integer_operators).

`%` requires integer operands. Ordered comparisons accept integers and floats,
but reject strings, booleans, and other types. Comparisons return a Boolean and
are binary: write `a <= b && b <= c`, rather than chaining `a <= b <= c`.

### Floats

```monkey
let x = 3.14;
let y = 1.25e-3;
2 + 0.5       // 2.5
5 / 2.0       // 2.5 (5 / 2 is still integer division: 2)
1 == 1.0      // true
9007199254740993 > 9007199254740992.0 // true
```

Floats use IEEE 754 binary64 (`float64`). A decimal literal consists of digits
with a fractional part (`.` followed by digits), an exponent (`e` or `E`,
optional sign, then digits), or both. A sign before the literal is a unary
operator. `.5` and `1.` are not accepted; write `0.5` and `1.0`.

- `+`, `-`, `*`, `/` produce Float when either operand is Float; the integer
  operand is converted to binary64, which may round large integers (not all
  integers beyond 2^53 are exactly representable). Integer-only operations
  retain their existing checked int64 semantics. `%` remains integer-only.
- Equality and ordered comparisons between Integer and Float compare the exact
  represented numeric values without rounding the integer to binary64. Float
  equality is exact, not approximate (`0.1 + 0.2 != 0.3`). Both signed zeros
  compare equal; Float zero is truthy, like Integer zero.
- Decimal parsing and floating arithmetic round to nearest (ties to even).
  Literal overflow is a syntax diagnostic; non-finite arithmetic results are
  runtime errors. Division by either signed zero is an error. Subnormal values
  and underflow to signed zero are allowed. NaN and infinity are not language
  values. REPL output uses shortest round-tripping decimal notation, adding
  `.0` when needed to retain Float syntax.
- Float values are not hash keys or array indices. `range()` remains
  integer-only. Explicit conversions use the functions below.

### Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, or legacy `NULL`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Legacy internal NULL or other types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime errors, not NULL results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and the legacy NULL value are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. Builtins share the engine-independent
`object.BuiltinFunction` contract in the `builtin` package.

### Operator Precedence

Binary operators are listed from highest to lowest precedence. Operators on
the same row associate left to right, except assignment, which associates
right to left. Function calls, indexing, and unary operators bind more tightly
than these binary operators; parentheses can override the grouping.

| Operators | Meaning |
|-----------|---------|
| `*`, `/`, `%` | Multiplication, division, remainder |
| `+`, `-` | Addition, subtraction |
| `<`, `<=`, `>`, `>=` | Ordered comparisons |
| `==`, `!=` | Equality comparisons |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `=`, `+=`, `-=`, `*=`, `/=` | Assignment |

For example, `20 % 6 * 3` evaluates to `6`, and `1 + 2 <= 7 % 4` evaluates
to `true`.

### Compound assignment

```monkey
let x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy parameter
is forced once and updated locally, not in the caller. A missing binding
fails before evaluating the right-hand side. Errors and control-flow exits
prevent the final store but do not roll back earlier side effects. Index
assignment and `%=` are not part of this feature.

### Booleans

```monkey
true
false
!true  // false
true == false  // false
true != false  // true
true && false  // false
true || false  // true
```

`&&` and `||` use short-circuit evaluation: the right-hand expression is
only evaluated when needed. `&&` has higher precedence than `||`, and both
operators return a Boolean (`true` or `false`), not the original operand.

### Strings

Strings support Unicode (including multibyte characters). Double-quoted strings
decode five escapes: `\n`, `\t`, `\r`, `\\`, and `\"`.
Unknown escapes are syntax errors, not silent substitutions. Raw newlines in
quoted strings remain supported. The lexer retains the full raw source span
while the token value contains the decoded string. Equality and hash keys
operate on the decoded contents, without Unicode normalization.

```monkey
let s = "Hello, World!";
let greeting = "こんにちは";
s + " Goodbye!"  // concatenation
"こんにちは"[1]   // Some(ん)
"日🙂本"[1]       // Some(🙂)
"日🙂本"[3]       // None
"abc"[-1]         // Some(c)
"abc"[-3]         // Some(a)
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return an Option
containing a one-code-point String, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns `Some(character)`; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map lookups use the same Option contract. Array indices
also accept negative positions; hash maps treat negative integers as keys.

### String functions

```monkey
split("a,,b", ",")           // ["a", "", "b"]
split("日本🙂", "")          // ["日", "本", "🙂"]
replace("猫と猫", "猫", "犬") // "犬と犬"
trim("  text  ")             // "text"
upper("école")               // "ÉCOLE"
lower("ÉCOLE")               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `split(s, sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `split("", "")` returns an empty array.
`replace(s, old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`trim(s)` removes leading and trailing Unicode whitespace.
`upper(s)` and `lower(s)` use locale-independent simple Unicode case
mapping (Go's standard library); they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### Option values

```monkey
let ch = "日本"[1];        // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or("日本"[2], "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some` rejects the legacy NULL value; `some(none())` remains a distinct
present nested Option. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`; static
`Option<T>` checking and exhaustive pattern matching are not implemented.

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays, hashes, functions, builtins, or ranges | `true` only for the same object; contents are not compared recursively |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Legacy internal null values | The same internal null singleton compares equal |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // false
let a = [1];
let b = a;
a == b               // true
range(3) == range(3)  // false
```

### If / Else

```monkey
if (x > 5) {
    x
} else {
    0
}
```

`if` is an expression and returns a value.

### For Loops

Monkey supports one form of for loop: `for name in iterable { ... }`.
The body must be enclosed in `{}`. The iterable can be a range, an array,
or an expression that evaluates to one of them.

```monkey
for i in range(2, 10) {
    print(i);
}
// prints 2, 3, ... 9

for value in [10, 20, 30] {
    print(value);
}
```

`range(end)`, `range(start, end)`, and `range(start, end, step)` take
integer arguments. The stop value is exclusive; the default step is 1,
and step cannot be zero. Negative steps iterate downward. Ranges are
lazy and do not allocate an array.

The loop variable belongs to a loop-local scope, so an outer variable
with the same name is not overwritten. Assignments to other variables
in outer scopes still work. A loop produces `null`; `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let n = 0;
let total = 0;
while n < 5 {
    n = n + 1;
    if (n == 2) { continue; }
    total = total + n;
}
total // 13: 1 + 3 + 4 + 5
```

The condition is evaluated before the first iteration and again before each
later iteration, including after `continue`. A false initial condition skips
the body. `break` exits without another condition evaluation. Conditions use
the same truthiness as `if`: `false` and the existing null value are false;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
loop-local child scope, created once and reused across iterations, just as in
`for`. A `let` inside the body stays in that child scope: later body executions
can see it, but the condition and code after the loop cannot. Assignment to an
existing outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let total = 0;
for i in range(1, 8) {
    if (i == 2) { continue; }
    if (i == 5) { break; }
    total = total + i;
}
total // 8: 1 + 3 + 4
```

Loop control applies only within the current function. A function declared or
called inside a loop cannot use `break` or `continue` to affect its caller's
loop; it may use them in a loop of its own. Use outside a loop is a syntax
error, including code in a nested function. The evaluator also rejects invalid
control in ASTs supplied directly by a host, preserving its source location.

`break` and `continue` take no value or label. The trailing semicolon may be
omitted before a newline, a closing brace, or EOF. A control statement stops
evaluation immediately, including when it occurs inside an `if` expression
used as an argument or assignment value. `return` and errors still propagate
through loops without being consumed.

A loop's control context covers its body. Its iterable (`for`) or condition
(`while`) is outside that context. If such an expression contains control
inside an `if` block, that control belongs to an enclosing loop body, if any;
otherwise it is a syntax error.

Single-line `//` comments end at the next newline. Block comments `/* ... */`
can span lines and nest (for example, `/* outer /* inner */ outer */`).
Comment markers inside strings are literal text; quotes and `//` inside a
block comment have no special meaning. An unfinished block comment is a located
syntax diagnostic at EOF. The REPL continues reading until the comment closes.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns `null`.


```monkey
let factorial = fn(n) {
    if (n == 0) {
        1
    } else {
        n * factorial(n - 1)
    }
};
```

### Lazy function parameters (call by name)

Function arguments are evaluated left to right by default, before the function
body runs. Prefix a parameter with `lazy` to defer evaluation of its argument
until the parameter is read. Every read evaluates the expression again (call
by name, not memoized call by need). An unused argument is never evaluated.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0)  // 42

let n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // null; no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression is evaluated in its original caller environment, not
the callee's local scope, and observes changes to captured bindings. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Assigning to a lazy parameter replaces its
local binding; it does not assign back to the caller's expression.

A deferred expression has a control-flow boundary: its own `return` completes
that expression, and an escaping `break` or `continue` produces a runtime
error instead of controlling the forcing function's loops.

`lazy` is contextual: `fn(lazy x)` declares a by-name parameter, while
`fn(lazy)` declares an ordinary parameter called lazy. Builtins and macros
keep their existing semantics. Macros are expanded before runtime, including
macro calls within lazy arguments; lazy evaluation only defers execution, not
macro expansion. Unlike macro substitution, it does not rewrite caller syntax.

### Macros (experimental)

The body of a `macro` is a syntax template. Before runtime evaluation, each
macro call substitutes its argument expressions for uses of the corresponding
parameters in that template. Calls use the same `name(arguments)` syntax as
ordinary functions.

```monkey
let twice = macro(x) { x + x; };
twice(3 + 1)  // expands to ((3 + 1) + (3 + 1)), yielding 8

let reverse = macro(a, b) { b - a; };
reverse(2 + 2, 10 - 5)  // evaluates (10 - 5) - (2 + 2), yielding 1
```

Arguments are syntax, so their evaluation depends on where the template uses
them. An unused argument is neither expanded nor evaluated. An argument used
twice is evaluated twice when both occurrences run. Runtime control flow still
applies: an expression in an untaken `if` branch is not evaluated.

```monkey
let ignore = macro(unused) { 42; };
ignore(missing)  // 42; missing is never evaluated

let counter = 0;
twice(counter = counter + 1)  // 3; counter is incremented twice and ends at 2
```

Templates can contain multiple statements, `if`, `for`, and `fn`. A `return`
exits the enclosing caller function; the macro does not introduce a separate
function call boundary. Argument evaluation and control flow are independent
of the name-resolution rules below.

Loops written inside a template support `break` and `continue`. These keywords
must belong to a loop in the parsed source: a template cannot contain a bare
`break` or `continue` that relies on a loop at its eventual call site. Control
inside a caller-supplied argument passes through macro expansion and affects
the innermost loop where that argument is inserted. If a template inserts it
inside a function, it cannot cross that function's boundary to control an outer
loop.

#### Hygienic names

Names introduced by a template are private to that expansion. Argument syntax
keeps its original name-resolution context, including through nested macro
calls. Internal names do not capture caller variables or escape into the
caller's namespace:

```monkey
let temp = 10;
let addOne = macro(value) { let temp = 1; value + temp; };
addOne(temp)  // 11
temp          // still 10
```

Free names in the template resolve at the definition site. Macro declarations
are currently top-level only, so this means the runtime session's top-level
environment, followed by builtins. A caller's local variable cannot replace a
template's helper function or builtin. Values are looked up at runtime, rather
than frozen when the macro is defined:

```monkey
let offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` still updates the same template scope, while functions and loops
have their usual child scopes. None of this adds a return or loop-control
boundary. Internally, identifiers carry syntax contexts; their displayed names
and source locations are unchanged.

#### Explicit identifier parameters

Use `name: ident` when a macro should deliberately refer to or declare a name
supplied by its caller. The argument must be an identifier, not an expression
or string. It is substituted in references **and binding positions** (`let`,
function parameters, and loop variables), keeping the supplied name's context:

```monkey
let remember = macro(name: ident, value) { let name = value; name + 1; };
remember(saved, 40)  // 41
saved                // 40; explicitly declared in the caller's scope

let increment = macro(target: ident) { target = target + 1; };
let calculate = fn(local) { increment(local); local; };
calculate(7)  // 8; explicitly updates the caller's local binding
```

The annotation describes the argument's syntax, not a runtime type. Other
parameters remain ordinary expression templates. Identifier arguments are
validated even if unused; unused expression arguments remain unexpanded and
unevaluated. `ident` is not a reserved word, and function parameter declarations
do not accept this annotation. Macro parameter names must be distinct.

Macros persist between REPL inputs and are not runtime function values.
Expression-parameter substitution respects bindings introduced by `let`,
function parameters, and loop variables. Expansion performs syntax substitution
only; there is no expansion-time evaluation of arithmetic, conditions, or
helper functions.

Binding analysis follows the syntax being expanded. A declaration within an
`if` branch shadows template parameters and macro names within that branch;
neither branch is executed to decide bindings after the conditional. Runtime
bindings from earlier REPL inputs are also outside this analysis. Use distinct
names for macros and runtime values, and avoid conditionally rebinding template
parameters or macro names.

Hygiene changes the previous implicit sharing behavior: replace a template's
exported `let saved = ...` with an identifier parameter, and pass caller-local
dependencies as arguments instead of relying on free names. Ordinary
`macro(...) { ... }` definitions and calls keep their syntax.

For code using the still older `quote` / `unquote` macro syntax, remove the
wrappers when migrating a template:

```monkey
// Before: obsolete syntax
let twice = macro(x) { quote(unquote(x) + unquote(x)); };

// After
let twice = macro(x) { x + x; };
```

`quote` and `unquote` no longer have special behavior. They are ordinary
identifiers and can be used as names for user-defined functions.

Incorrect argument counts, non-identifier arguments for `: ident` parameters,
and the 32-level nested expansion limit produce macro expansion errors.
Errors in the expanded body, such as division by zero,
are runtime errors. Both use the REPL diagnostic stream, and the REPL can
accept another submission afterward. Template nodes retain the definition's
source locations, substituted arguments retain their caller's source, and
runtime diagnostics include the macro call site. Expansion does not overwrite
the locations in a reusable definition.

For embedding, `evaluator.ExpandMacros` still returns `(ast.Node, error)`.
An `*evaluator.MacroExpansionError` exposes `Diagnostic()` with kind `macro`,
while its `Error()` method preserves the message-only form.

### Return

```monkey
let earlyReturn = fn(x) {
    if (x > 10) {
        return x;
    }
    x * 2
};
```

### Arrays

```monkey
let a = [1, 2, 3, "four", true];
a[0]    // Some(1)
a[-1]   // Some(true)
a[3]    // Some(four)
a[5]    // None
unwrap_or(a[0], 0) // 1
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // Some(value)
h[1]      // Some(one)
h[true]   // Some(yes)
h["missing"] // None
unwrap_or(h["key"], "") // "value"
```

Array subscripting, hash lookup, `first` and `last` always return an
Option, even when the value exists. Array indices accept the same
`[-len(a), len(a))` range as string indices and take O(1) time.
A negative integer hash key is just a key, not a position.
Non-Integer array indices and unhashable map keys are runtime diagnostics.
An explicitly stored None is a present payload: `[none()][0]` is Some(None),
while `[][0]` is None. For-in still iterates raw elements, not Options.

This is a breaking change from legacy direct-value lookups. Use
`is_some(a[i])` to test presence or `unwrap_or(a[i], fallback)` to obtain
a value. For nested indexing, handle each level explicitly, for example
`unwrap_or([[42]][0], [])[0]` returns Some(42). No automatic unwrapping
or truthiness-based presence check is added.

During the staged NULL migration, existing code or host-created containers
may still contain a legacy NULL. Looking up such a present payload reports
a diagnostic rather than manufacturing Some(NULL) or falsely returning None.
Use an explicit `none()` if absence is intentional. This transitional
boundary does not change array/hash construction, iteration or push.
`rest` returns a new array with the first element removed; empty and singleton
inputs both return an empty array.

### Built-in Functions

| Function | Description |
|----------|-------------|
| `type(value)` | Runtime type name as a string |
| `int(value)` / `float(value)` / `string(value)` | Explicit checked scalar conversions |
| `len(s)` | Length of string (Unicode-aware) or array |
| `split(s, sep)` | Split a string into an array of strings |
| `replace(s, old, new)` | Replace all non-overlapping matches |
| `trim(s)` | Trim surrounding Unicode whitespace |
| `upper(s)` / `lower(s)` | Simple Unicode case conversion |
| `some(value)` / `none()` | Construct an Option |
| `is_some(option)` | Test whether a value is present |
| `unwrap_or(option, fallback)` | Return the contained value or explicit fallback |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `print(...)` | Print values to the session's output stream |
| `args()` | Return the source file's command-line arguments as strings |
| `range(...)` | Lazy numeric range: `range(end)`, `range(start, end)`, or `range(start, end, step)` |

```monkey
let arr = [1, 2, 3];
len(arr)        // 3
first(arr)      // Some(1)
last(arr)       // Some(3)
first([])       // None
rest(arr)       // [2, 3]
rest([])        // []
push(arr, 4)    // [1, 2, 3, 4]

len("hello")    // 5
len("こんにちは")  // 5

print("Hello!", 42, true)
```

## Null compatibility and planned types

### Current interpreter behavior

There is no `null` literal or keyword; `null` remains an ordinary identifier.
The interpreter still returns a legacy internal null value for empty function
or block bodies, a false `if` without `else`, completed loops, and `print`.
Array/string indexing, missing hash keys, and empty `first` / `last` now
return explicit Options. `rest([])` and `rest([x])` return empty arrays.
Functions with no explicit `return` still return their last evaluated value.

This legacy value can be stored and passed to functions, but cannot be a hash
key. It compares equal to other internal null results, and unequal to every
other type. It and `false` are falsey; `0`, empty strings, and empty collections
are truthy. The REPL displays it as `null`. Runtime errors still propagate
immediately as diagnostics. These behaviors remain compatible during migration.

### Target design and staged migration

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
is non-null ordinary values: `Option<T>` represents absence, `Unit` represents
no meaningful result, and `Result<T, E>` represents a recoverable failure.
The runtime Option representation, string/array/hash lookup, and first/last
are implemented.
Unit, Result, static type checking and the remaining legacy NULL migrations
are **not implemented yet**.

| Current behavior | Target or decision for a follow-up task |
|------------------|-----------------------------------------|
| Empty bodies, `print`, completed loops | `Unit`; define its display and use in conditions |
| Empty `first` / `last`, missing hash keys | Option; present values are wrapped, missing values are None (#241) |
| Out-of-bounds indexing | String and array indexing return None; negative indices count from the end (#241) |
| `if` without `else` | Decide statement/`Unit` behavior versus value-returning expressions that require `else` or return `Option<T>` |
| `rest([])` | Returns an empty array (#241) |
| Runtime errors | Separate recoverable `Result` values from terminating diagnostics in [#210](https://github.com/smirror/monkey-go/issues/210) |

First, equality and the existing compatibility rules are fixed. Follow-up work
will introduce the runtime types and explicit handling one step at a time, with
migration examples and conformance tests for each changed API. A later static
checking stage must address types, exhaustive branching, and unhandled failures;
runtime `Option` / `Result` values alone do not prevent handling mistakes before
execution. The shared specification and conformance suite are tracked in
[#211](https://github.com/smirror/monkey-go/issues/211) and
[#212](https://github.com/smirror/monkey-go/issues/212).

## Source Locations

Tokens and parsed AST nodes retain a `token.Span` with a source name, the original
source text, and a half-open range `[Start, End)`. `Offset` is a zero-based UTF-8
byte offset; `Line` and `Column` are one-based, and columns count Unicode runes
(including a tab as one column). CRLF counts as one newline; lone CR and LF also
start a new line. EOF has a stable, zero-width span.

Use `lexer.NewWithFilename(filename, input)` to name a source; `lexer.New(input)`
remains available with an unnamed source. `Parser.Diagnostics()` returns syntax
errors with spans, while `Parser.Errors()` preserves the message-only API.
Unterminated strings and illegal characters are diagnosed instead of being
accepted or silently ending the input.

`ast.Node.Span()` covers the parsed expression or statement, including its
grouping/closing delimiters and a trailing semicolon when present. The node's
`Token.Span` still identifies its own literal, keyword, or operator. Sources are
immutable snapshots shared by nodes, so an earlier REPL definition keeps its
original text when later submissions are parsed. Manually constructed AST nodes
have an unknown (zero) span unless one is attached with `ast.SetSpan`.

## Diagnostics

Parser and runtime errors carry a kind, message, source span, and (for runtime
errors) the entered user-function call sites. `Parser.Errors()` and
`object.Error.Message`/`Inspect()` retain their message-only APIs. Use
`Parser.Diagnostics()` or `object.Error.Diagnostic()` for structured information,
and `diagnostic.Format` / `diagnostic.Write` to render it.

The command-line REPL writes diagnostics to stderr, and prompts/results to
stdout. `repl.Start(in, out)` retains combined output for compatibility;
`repl.StartWithErrorWriter(in, out, errOut)` separates diagnostics. The `print`
builtin uses the session's output writer in CLI, REPL and embedded execution.
Program input and a shared input-stream contract are tracked in #208.

Each complete REPL submission has a source name such as `<repl:1>`. A function
keeps the source that defined it, even when it is called by a later submission:

```text
>> let divide = fn(x) {
..   10 / x
.. };
fn(x){
(10 / x)
}
>> divide(0)
<repl:1>:2:6: runtime error: division by zero
  |   10 / x
  |      ^
  at divide (<repl:2>:1:1)
```

Frames run from the innermost call outward. Calls whose callee or arguments
failed before entry, calls with the wrong arity, and builtins do not add a user
function frame. The original error location is never replaced by an outer
statement's location. Syntax/runtime errors allow the REPL to continue;
input/output failures stop the session. Unfinished input at EOF is diagnosed by
the parser with its source location.

Locations use rune columns. ASCII source lines use a caret underline. Lines
containing non-ASCII text mark the offending range inline with `⟦` and `⟧`, for
example `"日本" ⟦+⟧ 1`. This works independently of terminal widths, including
emoji and combining sequences, and needs no external Unicode-width library.
An empty `⟦⟧` marks a zero-width position such as EOF. Tabs render as four spaces
and control characters are escaped. Multi-line ranges show their first line.
Hand-built ASTs without positions still produce message-only diagnostics.

The interpreter uses only the Go standard library. Tests additionally use rapid
for structured syntax generation and automatic shrinking of failing property
cases. Prefer the standard library and justify any future external module by a
concrete need.

## Feature
- [x] Unicode support
- [x] for-in loops
- [x] while loops
- [x] Syntax-template macros (`macro`, with ordinary call syntax)
- [x] logical operators

## Roadmap

### High Priority
- [x] Single-line comments (`//`)
- [x] Block comments (`/* */`)
- [x] Float type
- [x] Logical operators (`&&`, `||`)
- [x] Comparison operators (`<=`, `>=`)
- [x] Modulo operator (`%`)
- [x] `for-in` loops
- [x] `break` / `continue` within loops
- [x] `while` loops
- [x] Variable reassignment (`x = 10`)
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [ ] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`) with Option

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [ ] File I/O
- [ ] Explicit error handling (`Result`; migration tracked in #210)
- [ ] import / module system
- [ ] Standard input (`input()`)

# Reference

## main text

- [Writing An Interpreter In Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System For Monkey](https://interpreterbook.com/lost/)
- [Writing A Compiler In Go](https://compilerbook.com/)
- [monkey.org](https://monkeylang.org/)
- [official-code](https://interpreterbook.com/waiig_code_1.7.zip)

## subtext
- [kitasuke/monkey-go](https://github.com/kitasuke/monkey-go)
- [geovanisouza92/geo](https://github.com/geovanisouza92/geo)
- [skx/monkey](https://github.com/skx/monkey)
- [goby-lang/goby](https://github.com/goby-lang/goby)
- [prologic/monkey-lang](https://git.mills.io/prologic/monkey-lang)
- [newenclave/mico](https://github.com/newenclave/mico)
- [oldjun/pi](https://github.com/oldjun/pi)
- [ghost-language/ghost](https://github.com/ghost-language/ghost)
- [chrispine/crisp](https://github.com/chrispine/crisp)
- [langur](https://langurlang.org/)
- `*`[ludwigLanguage/ludwig](https://github.com/ludwigLanguage/ludwig)
- `*`[Flipez/rocket-lang](https://github.com/Flipez/rocket-lang)

`*` mean to be careful with license what uncertain or rigid.
 -fuzz='^FuzzStringIndexDirections```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
```

### Integers

```monkey
let a = 10;
let b = 3;
a + b  // 13
a - b  // 7
a * b  // 30
a / b  // 3
a % b  // 1
a < b  // false
a <= b // false
a > b  // true
a >= b // true
a == b // false
a != b // true
```

Integer arithmetic uses signed 64-bit values. Division by zero and overflow
(in addition, subtraction, multiplication, division, or unary minus) return
a Monkey runtime error rather than panicking or silently wrapping. Division
truncates toward zero.

`%` computes an integer remainder using the same truncation rule as division.
A nonzero remainder has the left operand's sign: `-5 % 3` is `-2`, while
`5 % -3` is `2`. A zero divisor returns `modulo by zero`. The remainder of
`MinInt64 % -1` is safely `0`, even though `MinInt64 / -1` returns an overflow
error. These remainder rules follow the [Go integer operator specification](https://go.dev/ref/spec#Integer_operators).

`%` requires integer operands. Ordered comparisons accept integers and floats,
but reject strings, booleans, and other types. Comparisons return a Boolean and
are binary: write `a <= b && b <= c`, rather than chaining `a <= b <= c`.

### Floats

```monkey
let x = 3.14;
let y = 1.25e-3;
2 + 0.5       // 2.5
5 / 2.0       // 2.5 (5 / 2 is still integer division: 2)
1 == 1.0      // true
9007199254740993 > 9007199254740992.0 // true
```

Floats use IEEE 754 binary64 (`float64`). A decimal literal consists of digits
with a fractional part (`.` followed by digits), an exponent (`e` or `E`,
optional sign, then digits), or both. A sign before the literal is a unary
operator. `.5` and `1.` are not accepted; write `0.5` and `1.0`.

- `+`, `-`, `*`, `/` produce Float when either operand is Float; the integer
  operand is converted to binary64, which may round large integers (not all
  integers beyond 2^53 are exactly representable). Integer-only operations
  retain their existing checked int64 semantics. `%` remains integer-only.
- Equality and ordered comparisons between Integer and Float compare the exact
  represented numeric values without rounding the integer to binary64. Float
  equality is exact, not approximate (`0.1 + 0.2 != 0.3`). Both signed zeros
  compare equal; Float zero is truthy, like Integer zero.
- Decimal parsing and floating arithmetic round to nearest (ties to even).
  Literal overflow is a syntax diagnostic; non-finite arithmetic results are
  runtime errors. Division by either signed zero is an error. Subnormal values
  and underflow to signed zero are allowed. NaN and infinity are not language
  values. REPL output uses shortest round-tripping decimal notation, adding
  `.0` when needed to retain Float syntax.
- Float values are not hash keys or array indices. `range()` remains
  integer-only. Explicit conversions use the functions below.

### Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, or legacy `NULL`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Legacy internal NULL or other types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime errors, not NULL results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and the legacy NULL value are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. Builtins share the engine-independent
`object.BuiltinFunction` contract in the `builtin` package.

### Operator Precedence

Binary operators are listed from highest to lowest precedence. Operators on
the same row associate left to right, except assignment, which associates
right to left. Function calls, indexing, and unary operators bind more tightly
than these binary operators; parentheses can override the grouping.

| Operators | Meaning |
|-----------|---------|
| `*`, `/`, `%` | Multiplication, division, remainder |
| `+`, `-` | Addition, subtraction |
| `<`, `<=`, `>`, `>=` | Ordered comparisons |
| `==`, `!=` | Equality comparisons |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `=`, `+=`, `-=`, `*=`, `/=` | Assignment |

For example, `20 % 6 * 3` evaluates to `6`, and `1 + 2 <= 7 % 4` evaluates
to `true`.

### Compound assignment

```monkey
let x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy parameter
is forced once and updated locally, not in the caller. A missing binding
fails before evaluating the right-hand side. Errors and control-flow exits
prevent the final store but do not roll back earlier side effects. Index
assignment and `%=` are not part of this feature.

### Booleans

```monkey
true
false
!true  // false
true == false  // false
true != false  // true
true && false  // false
true || false  // true
```

`&&` and `||` use short-circuit evaluation: the right-hand expression is
only evaluated when needed. `&&` has higher precedence than `||`, and both
operators return a Boolean (`true` or `false`), not the original operand.

### Strings

Strings support Unicode (including multibyte characters). Double-quoted strings
decode five escapes: `\n`, `\t`, `\r`, `\\`, and `\"`.
Unknown escapes are syntax errors, not silent substitutions. Raw newlines in
quoted strings remain supported. The lexer retains the full raw source span
while the token value contains the decoded string. Equality and hash keys
operate on the decoded contents, without Unicode normalization.

```monkey
let s = "Hello, World!";
let greeting = "こんにちは";
s + " Goodbye!"  // concatenation
"こんにちは"[1]   // Some(ん)
"日🙂本"[1]       // Some(🙂)
"日🙂本"[3]       // None
"abc"[-1]         // Some(c)
"abc"[-3]         // Some(a)
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return an Option
containing a one-code-point String, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns `Some(character)`; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map lookups use the same Option contract. Array indices
also accept negative positions; hash maps treat negative integers as keys.

### String functions

```monkey
split("a,,b", ",")           // ["a", "", "b"]
split("日本🙂", "")          // ["日", "本", "🙂"]
replace("猫と猫", "猫", "犬") // "犬と犬"
trim("  text  ")             // "text"
upper("école")               // "ÉCOLE"
lower("ÉCOLE")               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `split(s, sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `split("", "")` returns an empty array.
`replace(s, old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`trim(s)` removes leading and trailing Unicode whitespace.
`upper(s)` and `lower(s)` use locale-independent simple Unicode case
mapping (Go's standard library); they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### Option values

```monkey
let ch = "日本"[1];        // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or("日本"[2], "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some` rejects the legacy NULL value; `some(none())` remains a distinct
present nested Option. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`; static
`Option<T>` checking and exhaustive pattern matching are not implemented.

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays, hashes, functions, builtins, or ranges | `true` only for the same object; contents are not compared recursively |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Legacy internal null values | The same internal null singleton compares equal |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // false
let a = [1];
let b = a;
a == b               // true
range(3) == range(3)  // false
```

### If / Else

```monkey
if (x > 5) {
    x
} else {
    0
}
```

`if` is an expression and returns a value.

### For Loops

Monkey supports one form of for loop: `for name in iterable { ... }`.
The body must be enclosed in `{}`. The iterable can be a range, an array,
or an expression that evaluates to one of them.

```monkey
for i in range(2, 10) {
    print(i);
}
// prints 2, 3, ... 9

for value in [10, 20, 30] {
    print(value);
}
```

`range(end)`, `range(start, end)`, and `range(start, end, step)` take
integer arguments. The stop value is exclusive; the default step is 1,
and step cannot be zero. Negative steps iterate downward. Ranges are
lazy and do not allocate an array.

The loop variable belongs to a loop-local scope, so an outer variable
with the same name is not overwritten. Assignments to other variables
in outer scopes still work. A loop produces `null`; `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let n = 0;
let total = 0;
while n < 5 {
    n = n + 1;
    if (n == 2) { continue; }
    total = total + n;
}
total // 13: 1 + 3 + 4 + 5
```

The condition is evaluated before the first iteration and again before each
later iteration, including after `continue`. A false initial condition skips
the body. `break` exits without another condition evaluation. Conditions use
the same truthiness as `if`: `false` and the existing null value are false;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
loop-local child scope, created once and reused across iterations, just as in
`for`. A `let` inside the body stays in that child scope: later body executions
can see it, but the condition and code after the loop cannot. Assignment to an
existing outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let total = 0;
for i in range(1, 8) {
    if (i == 2) { continue; }
    if (i == 5) { break; }
    total = total + i;
}
total // 8: 1 + 3 + 4
```

Loop control applies only within the current function. A function declared or
called inside a loop cannot use `break` or `continue` to affect its caller's
loop; it may use them in a loop of its own. Use outside a loop is a syntax
error, including code in a nested function. The evaluator also rejects invalid
control in ASTs supplied directly by a host, preserving its source location.

`break` and `continue` take no value or label. The trailing semicolon may be
omitted before a newline, a closing brace, or EOF. A control statement stops
evaluation immediately, including when it occurs inside an `if` expression
used as an argument or assignment value. `return` and errors still propagate
through loops without being consumed.

A loop's control context covers its body. Its iterable (`for`) or condition
(`while`) is outside that context. If such an expression contains control
inside an `if` block, that control belongs to an enclosing loop body, if any;
otherwise it is a syntax error.

Single-line `//` comments end at the next newline. Block comments `/* ... */`
can span lines and nest (for example, `/* outer /* inner */ outer */`).
Comment markers inside strings are literal text; quotes and `//` inside a
block comment have no special meaning. An unfinished block comment is a located
syntax diagnostic at EOF. The REPL continues reading until the comment closes.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns `null`.


```monkey
let factorial = fn(n) {
    if (n == 0) {
        1
    } else {
        n * factorial(n - 1)
    }
};
```

### Lazy function parameters (call by name)

Function arguments are evaluated left to right by default, before the function
body runs. Prefix a parameter with `lazy` to defer evaluation of its argument
until the parameter is read. Every read evaluates the expression again (call
by name, not memoized call by need). An unused argument is never evaluated.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0)  // 42

let n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // null; no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression is evaluated in its original caller environment, not
the callee's local scope, and observes changes to captured bindings. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Assigning to a lazy parameter replaces its
local binding; it does not assign back to the caller's expression.

A deferred expression has a control-flow boundary: its own `return` completes
that expression, and an escaping `break` or `continue` produces a runtime
error instead of controlling the forcing function's loops.

`lazy` is contextual: `fn(lazy x)` declares a by-name parameter, while
`fn(lazy)` declares an ordinary parameter called lazy. Builtins and macros
keep their existing semantics. Macros are expanded before runtime, including
macro calls within lazy arguments; lazy evaluation only defers execution, not
macro expansion. Unlike macro substitution, it does not rewrite caller syntax.

### Macros (experimental)

The body of a `macro` is a syntax template. Before runtime evaluation, each
macro call substitutes its argument expressions for uses of the corresponding
parameters in that template. Calls use the same `name(arguments)` syntax as
ordinary functions.

```monkey
let twice = macro(x) { x + x; };
twice(3 + 1)  // expands to ((3 + 1) + (3 + 1)), yielding 8

let reverse = macro(a, b) { b - a; };
reverse(2 + 2, 10 - 5)  // evaluates (10 - 5) - (2 + 2), yielding 1
```

Arguments are syntax, so their evaluation depends on where the template uses
them. An unused argument is neither expanded nor evaluated. An argument used
twice is evaluated twice when both occurrences run. Runtime control flow still
applies: an expression in an untaken `if` branch is not evaluated.

```monkey
let ignore = macro(unused) { 42; };
ignore(missing)  // 42; missing is never evaluated

let counter = 0;
twice(counter = counter + 1)  // 3; counter is incremented twice and ends at 2
```

Templates can contain multiple statements, `if`, `for`, and `fn`. A `return`
exits the enclosing caller function; the macro does not introduce a separate
function call boundary. Argument evaluation and control flow are independent
of the name-resolution rules below.

Loops written inside a template support `break` and `continue`. These keywords
must belong to a loop in the parsed source: a template cannot contain a bare
`break` or `continue` that relies on a loop at its eventual call site. Control
inside a caller-supplied argument passes through macro expansion and affects
the innermost loop where that argument is inserted. If a template inserts it
inside a function, it cannot cross that function's boundary to control an outer
loop.

#### Hygienic names

Names introduced by a template are private to that expansion. Argument syntax
keeps its original name-resolution context, including through nested macro
calls. Internal names do not capture caller variables or escape into the
caller's namespace:

```monkey
let temp = 10;
let addOne = macro(value) { let temp = 1; value + temp; };
addOne(temp)  // 11
temp          // still 10
```

Free names in the template resolve at the definition site. Macro declarations
are currently top-level only, so this means the runtime session's top-level
environment, followed by builtins. A caller's local variable cannot replace a
template's helper function or builtin. Values are looked up at runtime, rather
than frozen when the macro is defined:

```monkey
let offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` still updates the same template scope, while functions and loops
have their usual child scopes. None of this adds a return or loop-control
boundary. Internally, identifiers carry syntax contexts; their displayed names
and source locations are unchanged.

#### Explicit identifier parameters

Use `name: ident` when a macro should deliberately refer to or declare a name
supplied by its caller. The argument must be an identifier, not an expression
or string. It is substituted in references **and binding positions** (`let`,
function parameters, and loop variables), keeping the supplied name's context:

```monkey
let remember = macro(name: ident, value) { let name = value; name + 1; };
remember(saved, 40)  // 41
saved                // 40; explicitly declared in the caller's scope

let increment = macro(target: ident) { target = target + 1; };
let calculate = fn(local) { increment(local); local; };
calculate(7)  // 8; explicitly updates the caller's local binding
```

The annotation describes the argument's syntax, not a runtime type. Other
parameters remain ordinary expression templates. Identifier arguments are
validated even if unused; unused expression arguments remain unexpanded and
unevaluated. `ident` is not a reserved word, and function parameter declarations
do not accept this annotation. Macro parameter names must be distinct.

Macros persist between REPL inputs and are not runtime function values.
Expression-parameter substitution respects bindings introduced by `let`,
function parameters, and loop variables. Expansion performs syntax substitution
only; there is no expansion-time evaluation of arithmetic, conditions, or
helper functions.

Binding analysis follows the syntax being expanded. A declaration within an
`if` branch shadows template parameters and macro names within that branch;
neither branch is executed to decide bindings after the conditional. Runtime
bindings from earlier REPL inputs are also outside this analysis. Use distinct
names for macros and runtime values, and avoid conditionally rebinding template
parameters or macro names.

Hygiene changes the previous implicit sharing behavior: replace a template's
exported `let saved = ...` with an identifier parameter, and pass caller-local
dependencies as arguments instead of relying on free names. Ordinary
`macro(...) { ... }` definitions and calls keep their syntax.

For code using the still older `quote` / `unquote` macro syntax, remove the
wrappers when migrating a template:

```monkey
// Before: obsolete syntax
let twice = macro(x) { quote(unquote(x) + unquote(x)); };

// After
let twice = macro(x) { x + x; };
```

`quote` and `unquote` no longer have special behavior. They are ordinary
identifiers and can be used as names for user-defined functions.

Incorrect argument counts, non-identifier arguments for `: ident` parameters,
and the 32-level nested expansion limit produce macro expansion errors.
Errors in the expanded body, such as division by zero,
are runtime errors. Both use the REPL diagnostic stream, and the REPL can
accept another submission afterward. Template nodes retain the definition's
source locations, substituted arguments retain their caller's source, and
runtime diagnostics include the macro call site. Expansion does not overwrite
the locations in a reusable definition.

For embedding, `evaluator.ExpandMacros` still returns `(ast.Node, error)`.
An `*evaluator.MacroExpansionError` exposes `Diagnostic()` with kind `macro`,
while its `Error()` method preserves the message-only form.

### Return

```monkey
let earlyReturn = fn(x) {
    if (x > 10) {
        return x;
    }
    x * 2
};
```

### Arrays

```monkey
let a = [1, 2, 3, "four", true];
a[0]    // Some(1)
a[-1]   // Some(true)
a[3]    // Some(four)
a[5]    // None
unwrap_or(a[0], 0) // 1
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // Some(value)
h[1]      // Some(one)
h[true]   // Some(yes)
h["missing"] // None
unwrap_or(h["key"], "") // "value"
```

Array subscripting, hash lookup, `first` and `last` always return an
Option, even when the value exists. Array indices accept the same
`[-len(a), len(a))` range as string indices and take O(1) time.
A negative integer hash key is just a key, not a position.
Non-Integer array indices and unhashable map keys are runtime diagnostics.
An explicitly stored None is a present payload: `[none()][0]` is Some(None),
while `[][0]` is None. For-in still iterates raw elements, not Options.

This is a breaking change from legacy direct-value lookups. Use
`is_some(a[i])` to test presence or `unwrap_or(a[i], fallback)` to obtain
a value. For nested indexing, handle each level explicitly, for example
`unwrap_or([[42]][0], [])[0]` returns Some(42). No automatic unwrapping
or truthiness-based presence check is added.

During the staged NULL migration, existing code or host-created containers
may still contain a legacy NULL. Looking up such a present payload reports
a diagnostic rather than manufacturing Some(NULL) or falsely returning None.
Use an explicit `none()` if absence is intentional. This transitional
boundary does not change array/hash construction, iteration or push.
`rest` returns a new array with the first element removed; empty and singleton
inputs both return an empty array.

### Built-in Functions

| Function | Description |
|----------|-------------|
| `type(value)` | Runtime type name as a string |
| `int(value)` / `float(value)` / `string(value)` | Explicit checked scalar conversions |
| `len(s)` | Length of string (Unicode-aware) or array |
| `split(s, sep)` | Split a string into an array of strings |
| `replace(s, old, new)` | Replace all non-overlapping matches |
| `trim(s)` | Trim surrounding Unicode whitespace |
| `upper(s)` / `lower(s)` | Simple Unicode case conversion |
| `some(value)` / `none()` | Construct an Option |
| `is_some(option)` | Test whether a value is present |
| `unwrap_or(option, fallback)` | Return the contained value or explicit fallback |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `print(...)` | Print values to the session's output stream |
| `args()` | Return the source file's command-line arguments as strings |
| `range(...)` | Lazy numeric range: `range(end)`, `range(start, end)`, or `range(start, end, step)` |

```monkey
let arr = [1, 2, 3];
len(arr)        // 3
first(arr)      // Some(1)
last(arr)       // Some(3)
first([])       // None
rest(arr)       // [2, 3]
rest([])        // []
push(arr, 4)    // [1, 2, 3, 4]

len("hello")    // 5
len("こんにちは")  // 5

print("Hello!", 42, true)
```

## Null compatibility and planned types

### Current interpreter behavior

There is no `null` literal or keyword; `null` remains an ordinary identifier.
The interpreter still returns a legacy internal null value for empty function
or block bodies, a false `if` without `else`, completed loops, and `print`.
Array/string indexing, missing hash keys, and empty `first` / `last` now
return explicit Options. `rest([])` and `rest([x])` return empty arrays.
Functions with no explicit `return` still return their last evaluated value.

This legacy value can be stored and passed to functions, but cannot be a hash
key. It compares equal to other internal null results, and unequal to every
other type. It and `false` are falsey; `0`, empty strings, and empty collections
are truthy. The REPL displays it as `null`. Runtime errors still propagate
immediately as diagnostics. These behaviors remain compatible during migration.

### Target design and staged migration

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
is non-null ordinary values: `Option<T>` represents absence, `Unit` represents
no meaningful result, and `Result<T, E>` represents a recoverable failure.
The runtime Option representation, string/array/hash lookup, and first/last
are implemented.
Unit, Result, static type checking and the remaining legacy NULL migrations
are **not implemented yet**.

| Current behavior | Target or decision for a follow-up task |
|------------------|-----------------------------------------|
| Empty bodies, `print`, completed loops | `Unit`; define its display and use in conditions |
| Empty `first` / `last`, missing hash keys | Option; present values are wrapped, missing values are None (#241) |
| Out-of-bounds indexing | String and array indexing return None; negative indices count from the end (#241) |
| `if` without `else` | Decide statement/`Unit` behavior versus value-returning expressions that require `else` or return `Option<T>` |
| `rest([])` | Returns an empty array (#241) |
| Runtime errors | Separate recoverable `Result` values from terminating diagnostics in [#210](https://github.com/smirror/monkey-go/issues/210) |

First, equality and the existing compatibility rules are fixed. Follow-up work
will introduce the runtime types and explicit handling one step at a time, with
migration examples and conformance tests for each changed API. A later static
checking stage must address types, exhaustive branching, and unhandled failures;
runtime `Option` / `Result` values alone do not prevent handling mistakes before
execution. The shared specification and conformance suite are tracked in
[#211](https://github.com/smirror/monkey-go/issues/211) and
[#212](https://github.com/smirror/monkey-go/issues/212).

## Source Locations

Tokens and parsed AST nodes retain a `token.Span` with a source name, the original
source text, and a half-open range `[Start, End)`. `Offset` is a zero-based UTF-8
byte offset; `Line` and `Column` are one-based, and columns count Unicode runes
(including a tab as one column). CRLF counts as one newline; lone CR and LF also
start a new line. EOF has a stable, zero-width span.

Use `lexer.NewWithFilename(filename, input)` to name a source; `lexer.New(input)`
remains available with an unnamed source. `Parser.Diagnostics()` returns syntax
errors with spans, while `Parser.Errors()` preserves the message-only API.
Unterminated strings and illegal characters are diagnosed instead of being
accepted or silently ending the input.

`ast.Node.Span()` covers the parsed expression or statement, including its
grouping/closing delimiters and a trailing semicolon when present. The node's
`Token.Span` still identifies its own literal, keyword, or operator. Sources are
immutable snapshots shared by nodes, so an earlier REPL definition keeps its
original text when later submissions are parsed. Manually constructed AST nodes
have an unknown (zero) span unless one is attached with `ast.SetSpan`.

## Diagnostics

Parser and runtime errors carry a kind, message, source span, and (for runtime
errors) the entered user-function call sites. `Parser.Errors()` and
`object.Error.Message`/`Inspect()` retain their message-only APIs. Use
`Parser.Diagnostics()` or `object.Error.Diagnostic()` for structured information,
and `diagnostic.Format` / `diagnostic.Write` to render it.

The command-line REPL writes diagnostics to stderr, and prompts/results to
stdout. `repl.Start(in, out)` retains combined output for compatibility;
`repl.StartWithErrorWriter(in, out, errOut)` separates diagnostics. The `print`
builtin uses the session's output writer in CLI, REPL and embedded execution.
Program input and a shared input-stream contract are tracked in #208.

Each complete REPL submission has a source name such as `<repl:1>`. A function
keeps the source that defined it, even when it is called by a later submission:

```text
>> let divide = fn(x) {
..   10 / x
.. };
fn(x){
(10 / x)
}
>> divide(0)
<repl:1>:2:6: runtime error: division by zero
  |   10 / x
  |      ^
  at divide (<repl:2>:1:1)
```

Frames run from the innermost call outward. Calls whose callee or arguments
failed before entry, calls with the wrong arity, and builtins do not add a user
function frame. The original error location is never replaced by an outer
statement's location. Syntax/runtime errors allow the REPL to continue;
input/output failures stop the session. Unfinished input at EOF is diagnosed by
the parser with its source location.

Locations use rune columns. ASCII source lines use a caret underline. Lines
containing non-ASCII text mark the offending range inline with `⟦` and `⟧`, for
example `"日本" ⟦+⟧ 1`. This works independently of terminal widths, including
emoji and combining sequences, and needs no external Unicode-width library.
An empty `⟦⟧` marks a zero-width position such as EOF. Tabs render as four spaces
and control characters are escaped. Multi-line ranges show their first line.
Hand-built ASTs without positions still produce message-only diagnostics.

The interpreter uses only the Go standard library. Tests additionally use rapid
for structured syntax generation and automatic shrinking of failing property
cases. Prefer the standard library and justify any future external module by a
concrete need.

## Feature
- [x] Unicode support
- [x] for-in loops
- [x] while loops
- [x] Syntax-template macros (`macro`, with ordinary call syntax)
- [x] logical operators

## Roadmap

### High Priority
- [x] Single-line comments (`//`)
- [x] Block comments (`/* */`)
- [x] Float type
- [x] Logical operators (`&&`, `||`)
- [x] Comparison operators (`<=`, `>=`)
- [x] Modulo operator (`%`)
- [x] `for-in` loops
- [x] `break` / `continue` within loops
- [x] `while` loops
- [x] Variable reassignment (`x = 10`)
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [ ] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`) with Option

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [ ] File I/O
- [ ] Explicit error handling (`Result`; migration tracked in #210)
- [ ] import / module system
- [ ] Standard input (`input()`)

# Reference

## main text

- [Writing An Interpreter In Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System For Monkey](https://interpreterbook.com/lost/)
- [Writing A Compiler In Go](https://compilerbook.com/)
- [monkey.org](https://monkeylang.org/)
- [official-code](https://interpreterbook.com/waiig_code_1.7.zip)

## subtext
- [kitasuke/monkey-go](https://github.com/kitasuke/monkey-go)
- [geovanisouza92/geo](https://github.com/geovanisouza92/geo)
- [skx/monkey](https://github.com/skx/monkey)
- [goby-lang/goby](https://github.com/goby-lang/goby)
- [prologic/monkey-lang](https://git.mills.io/prologic/monkey-lang)
- [newenclave/mico](https://github.com/newenclave/mico)
- [oldjun/pi](https://github.com/oldjun/pi)
- [ghost-language/ghost](https://github.com/ghost-language/ghost)
- [chrispine/crisp](https://github.com/chrispine/crisp)
- [langur](https://langurlang.org/)
- `*`[ludwigLanguage/ludwig](https://github.com/ludwigLanguage/ludwig)
- `*`[Flipez/rocket-lang](https://github.com/Flipez/rocket-lang)

`*` mean to be careful with license what uncertain or rigid.
 -fuzztime=30s -parallel=2
go test ./builtin -run='^```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
```

### Integers

```monkey
let a = 10;
let b = 3;
a + b  // 13
a - b  // 7
a * b  // 30
a / b  // 3
a % b  // 1
a < b  // false
a <= b // false
a > b  // true
a >= b // true
a == b // false
a != b // true
```

Integer arithmetic uses signed 64-bit values. Division by zero and overflow
(in addition, subtraction, multiplication, division, or unary minus) return
a Monkey runtime error rather than panicking or silently wrapping. Division
truncates toward zero.

`%` computes an integer remainder using the same truncation rule as division.
A nonzero remainder has the left operand's sign: `-5 % 3` is `-2`, while
`5 % -3` is `2`. A zero divisor returns `modulo by zero`. The remainder of
`MinInt64 % -1` is safely `0`, even though `MinInt64 / -1` returns an overflow
error. These remainder rules follow the [Go integer operator specification](https://go.dev/ref/spec#Integer_operators).

`%` requires integer operands. Ordered comparisons accept integers and floats,
but reject strings, booleans, and other types. Comparisons return a Boolean and
are binary: write `a <= b && b <= c`, rather than chaining `a <= b <= c`.

### Floats

```monkey
let x = 3.14;
let y = 1.25e-3;
2 + 0.5       // 2.5
5 / 2.0       // 2.5 (5 / 2 is still integer division: 2)
1 == 1.0      // true
9007199254740993 > 9007199254740992.0 // true
```

Floats use IEEE 754 binary64 (`float64`). A decimal literal consists of digits
with a fractional part (`.` followed by digits), an exponent (`e` or `E`,
optional sign, then digits), or both. A sign before the literal is a unary
operator. `.5` and `1.` are not accepted; write `0.5` and `1.0`.

- `+`, `-`, `*`, `/` produce Float when either operand is Float; the integer
  operand is converted to binary64, which may round large integers (not all
  integers beyond 2^53 are exactly representable). Integer-only operations
  retain their existing checked int64 semantics. `%` remains integer-only.
- Equality and ordered comparisons between Integer and Float compare the exact
  represented numeric values without rounding the integer to binary64. Float
  equality is exact, not approximate (`0.1 + 0.2 != 0.3`). Both signed zeros
  compare equal; Float zero is truthy, like Integer zero.
- Decimal parsing and floating arithmetic round to nearest (ties to even).
  Literal overflow is a syntax diagnostic; non-finite arithmetic results are
  runtime errors. Division by either signed zero is an error. Subnormal values
  and underflow to signed zero are allowed. NaN and infinity are not language
  values. REPL output uses shortest round-tripping decimal notation, adding
  `.0` when needed to retain Float syntax.
- Float values are not hash keys or array indices. `range()` remains
  integer-only. Explicit conversions use the functions below.

### Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, or legacy `NULL`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Legacy internal NULL or other types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime errors, not NULL results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and the legacy NULL value are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. Builtins share the engine-independent
`object.BuiltinFunction` contract in the `builtin` package.

### Operator Precedence

Binary operators are listed from highest to lowest precedence. Operators on
the same row associate left to right, except assignment, which associates
right to left. Function calls, indexing, and unary operators bind more tightly
than these binary operators; parentheses can override the grouping.

| Operators | Meaning |
|-----------|---------|
| `*`, `/`, `%` | Multiplication, division, remainder |
| `+`, `-` | Addition, subtraction |
| `<`, `<=`, `>`, `>=` | Ordered comparisons |
| `==`, `!=` | Equality comparisons |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `=`, `+=`, `-=`, `*=`, `/=` | Assignment |

For example, `20 % 6 * 3` evaluates to `6`, and `1 + 2 <= 7 % 4` evaluates
to `true`.

### Compound assignment

```monkey
let x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy parameter
is forced once and updated locally, not in the caller. A missing binding
fails before evaluating the right-hand side. Errors and control-flow exits
prevent the final store but do not roll back earlier side effects. Index
assignment and `%=` are not part of this feature.

### Booleans

```monkey
true
false
!true  // false
true == false  // false
true != false  // true
true && false  // false
true || false  // true
```

`&&` and `||` use short-circuit evaluation: the right-hand expression is
only evaluated when needed. `&&` has higher precedence than `||`, and both
operators return a Boolean (`true` or `false`), not the original operand.

### Strings

Strings support Unicode (including multibyte characters). Double-quoted strings
decode five escapes: `\n`, `\t`, `\r`, `\\`, and `\"`.
Unknown escapes are syntax errors, not silent substitutions. Raw newlines in
quoted strings remain supported. The lexer retains the full raw source span
while the token value contains the decoded string. Equality and hash keys
operate on the decoded contents, without Unicode normalization.

```monkey
let s = "Hello, World!";
let greeting = "こんにちは";
s + " Goodbye!"  // concatenation
"こんにちは"[1]   // Some(ん)
"日🙂本"[1]       // Some(🙂)
"日🙂本"[3]       // None
"abc"[-1]         // Some(c)
"abc"[-3]         // Some(a)
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return an Option
containing a one-code-point String, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns `Some(character)`; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map lookups use the same Option contract. Array indices
also accept negative positions; hash maps treat negative integers as keys.

### String functions

```monkey
split("a,,b", ",")           // ["a", "", "b"]
split("日本🙂", "")          // ["日", "本", "🙂"]
replace("猫と猫", "猫", "犬") // "犬と犬"
trim("  text  ")             // "text"
upper("école")               // "ÉCOLE"
lower("ÉCOLE")               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `split(s, sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `split("", "")` returns an empty array.
`replace(s, old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`trim(s)` removes leading and trailing Unicode whitespace.
`upper(s)` and `lower(s)` use locale-independent simple Unicode case
mapping (Go's standard library); they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### Option values

```monkey
let ch = "日本"[1];        // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or("日本"[2], "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some` rejects the legacy NULL value; `some(none())` remains a distinct
present nested Option. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`; static
`Option<T>` checking and exhaustive pattern matching are not implemented.

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays, hashes, functions, builtins, or ranges | `true` only for the same object; contents are not compared recursively |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Legacy internal null values | The same internal null singleton compares equal |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // false
let a = [1];
let b = a;
a == b               // true
range(3) == range(3)  // false
```

### If / Else

```monkey
if (x > 5) {
    x
} else {
    0
}
```

`if` is an expression and returns a value.

### For Loops

Monkey supports one form of for loop: `for name in iterable { ... }`.
The body must be enclosed in `{}`. The iterable can be a range, an array,
or an expression that evaluates to one of them.

```monkey
for i in range(2, 10) {
    print(i);
}
// prints 2, 3, ... 9

for value in [10, 20, 30] {
    print(value);
}
```

`range(end)`, `range(start, end)`, and `range(start, end, step)` take
integer arguments. The stop value is exclusive; the default step is 1,
and step cannot be zero. Negative steps iterate downward. Ranges are
lazy and do not allocate an array.

The loop variable belongs to a loop-local scope, so an outer variable
with the same name is not overwritten. Assignments to other variables
in outer scopes still work. A loop produces `null`; `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let n = 0;
let total = 0;
while n < 5 {
    n = n + 1;
    if (n == 2) { continue; }
    total = total + n;
}
total // 13: 1 + 3 + 4 + 5
```

The condition is evaluated before the first iteration and again before each
later iteration, including after `continue`. A false initial condition skips
the body. `break` exits without another condition evaluation. Conditions use
the same truthiness as `if`: `false` and the existing null value are false;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
loop-local child scope, created once and reused across iterations, just as in
`for`. A `let` inside the body stays in that child scope: later body executions
can see it, but the condition and code after the loop cannot. Assignment to an
existing outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let total = 0;
for i in range(1, 8) {
    if (i == 2) { continue; }
    if (i == 5) { break; }
    total = total + i;
}
total // 8: 1 + 3 + 4
```

Loop control applies only within the current function. A function declared or
called inside a loop cannot use `break` or `continue` to affect its caller's
loop; it may use them in a loop of its own. Use outside a loop is a syntax
error, including code in a nested function. The evaluator also rejects invalid
control in ASTs supplied directly by a host, preserving its source location.

`break` and `continue` take no value or label. The trailing semicolon may be
omitted before a newline, a closing brace, or EOF. A control statement stops
evaluation immediately, including when it occurs inside an `if` expression
used as an argument or assignment value. `return` and errors still propagate
through loops without being consumed.

A loop's control context covers its body. Its iterable (`for`) or condition
(`while`) is outside that context. If such an expression contains control
inside an `if` block, that control belongs to an enclosing loop body, if any;
otherwise it is a syntax error.

Single-line `//` comments end at the next newline. Block comments `/* ... */`
can span lines and nest (for example, `/* outer /* inner */ outer */`).
Comment markers inside strings are literal text; quotes and `//` inside a
block comment have no special meaning. An unfinished block comment is a located
syntax diagnostic at EOF. The REPL continues reading until the comment closes.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns `null`.


```monkey
let factorial = fn(n) {
    if (n == 0) {
        1
    } else {
        n * factorial(n - 1)
    }
};
```

### Lazy function parameters (call by name)

Function arguments are evaluated left to right by default, before the function
body runs. Prefix a parameter with `lazy` to defer evaluation of its argument
until the parameter is read. Every read evaluates the expression again (call
by name, not memoized call by need). An unused argument is never evaluated.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0)  // 42

let n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // null; no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression is evaluated in its original caller environment, not
the callee's local scope, and observes changes to captured bindings. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Assigning to a lazy parameter replaces its
local binding; it does not assign back to the caller's expression.

A deferred expression has a control-flow boundary: its own `return` completes
that expression, and an escaping `break` or `continue` produces a runtime
error instead of controlling the forcing function's loops.

`lazy` is contextual: `fn(lazy x)` declares a by-name parameter, while
`fn(lazy)` declares an ordinary parameter called lazy. Builtins and macros
keep their existing semantics. Macros are expanded before runtime, including
macro calls within lazy arguments; lazy evaluation only defers execution, not
macro expansion. Unlike macro substitution, it does not rewrite caller syntax.

### Macros (experimental)

The body of a `macro` is a syntax template. Before runtime evaluation, each
macro call substitutes its argument expressions for uses of the corresponding
parameters in that template. Calls use the same `name(arguments)` syntax as
ordinary functions.

```monkey
let twice = macro(x) { x + x; };
twice(3 + 1)  // expands to ((3 + 1) + (3 + 1)), yielding 8

let reverse = macro(a, b) { b - a; };
reverse(2 + 2, 10 - 5)  // evaluates (10 - 5) - (2 + 2), yielding 1
```

Arguments are syntax, so their evaluation depends on where the template uses
them. An unused argument is neither expanded nor evaluated. An argument used
twice is evaluated twice when both occurrences run. Runtime control flow still
applies: an expression in an untaken `if` branch is not evaluated.

```monkey
let ignore = macro(unused) { 42; };
ignore(missing)  // 42; missing is never evaluated

let counter = 0;
twice(counter = counter + 1)  // 3; counter is incremented twice and ends at 2
```

Templates can contain multiple statements, `if`, `for`, and `fn`. A `return`
exits the enclosing caller function; the macro does not introduce a separate
function call boundary. Argument evaluation and control flow are independent
of the name-resolution rules below.

Loops written inside a template support `break` and `continue`. These keywords
must belong to a loop in the parsed source: a template cannot contain a bare
`break` or `continue` that relies on a loop at its eventual call site. Control
inside a caller-supplied argument passes through macro expansion and affects
the innermost loop where that argument is inserted. If a template inserts it
inside a function, it cannot cross that function's boundary to control an outer
loop.

#### Hygienic names

Names introduced by a template are private to that expansion. Argument syntax
keeps its original name-resolution context, including through nested macro
calls. Internal names do not capture caller variables or escape into the
caller's namespace:

```monkey
let temp = 10;
let addOne = macro(value) { let temp = 1; value + temp; };
addOne(temp)  // 11
temp          // still 10
```

Free names in the template resolve at the definition site. Macro declarations
are currently top-level only, so this means the runtime session's top-level
environment, followed by builtins. A caller's local variable cannot replace a
template's helper function or builtin. Values are looked up at runtime, rather
than frozen when the macro is defined:

```monkey
let offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` still updates the same template scope, while functions and loops
have their usual child scopes. None of this adds a return or loop-control
boundary. Internally, identifiers carry syntax contexts; their displayed names
and source locations are unchanged.

#### Explicit identifier parameters

Use `name: ident` when a macro should deliberately refer to or declare a name
supplied by its caller. The argument must be an identifier, not an expression
or string. It is substituted in references **and binding positions** (`let`,
function parameters, and loop variables), keeping the supplied name's context:

```monkey
let remember = macro(name: ident, value) { let name = value; name + 1; };
remember(saved, 40)  // 41
saved                // 40; explicitly declared in the caller's scope

let increment = macro(target: ident) { target = target + 1; };
let calculate = fn(local) { increment(local); local; };
calculate(7)  // 8; explicitly updates the caller's local binding
```

The annotation describes the argument's syntax, not a runtime type. Other
parameters remain ordinary expression templates. Identifier arguments are
validated even if unused; unused expression arguments remain unexpanded and
unevaluated. `ident` is not a reserved word, and function parameter declarations
do not accept this annotation. Macro parameter names must be distinct.

Macros persist between REPL inputs and are not runtime function values.
Expression-parameter substitution respects bindings introduced by `let`,
function parameters, and loop variables. Expansion performs syntax substitution
only; there is no expansion-time evaluation of arithmetic, conditions, or
helper functions.

Binding analysis follows the syntax being expanded. A declaration within an
`if` branch shadows template parameters and macro names within that branch;
neither branch is executed to decide bindings after the conditional. Runtime
bindings from earlier REPL inputs are also outside this analysis. Use distinct
names for macros and runtime values, and avoid conditionally rebinding template
parameters or macro names.

Hygiene changes the previous implicit sharing behavior: replace a template's
exported `let saved = ...` with an identifier parameter, and pass caller-local
dependencies as arguments instead of relying on free names. Ordinary
`macro(...) { ... }` definitions and calls keep their syntax.

For code using the still older `quote` / `unquote` macro syntax, remove the
wrappers when migrating a template:

```monkey
// Before: obsolete syntax
let twice = macro(x) { quote(unquote(x) + unquote(x)); };

// After
let twice = macro(x) { x + x; };
```

`quote` and `unquote` no longer have special behavior. They are ordinary
identifiers and can be used as names for user-defined functions.

Incorrect argument counts, non-identifier arguments for `: ident` parameters,
and the 32-level nested expansion limit produce macro expansion errors.
Errors in the expanded body, such as division by zero,
are runtime errors. Both use the REPL diagnostic stream, and the REPL can
accept another submission afterward. Template nodes retain the definition's
source locations, substituted arguments retain their caller's source, and
runtime diagnostics include the macro call site. Expansion does not overwrite
the locations in a reusable definition.

For embedding, `evaluator.ExpandMacros` still returns `(ast.Node, error)`.
An `*evaluator.MacroExpansionError` exposes `Diagnostic()` with kind `macro`,
while its `Error()` method preserves the message-only form.

### Return

```monkey
let earlyReturn = fn(x) {
    if (x > 10) {
        return x;
    }
    x * 2
};
```

### Arrays

```monkey
let a = [1, 2, 3, "four", true];
a[0]    // Some(1)
a[-1]   // Some(true)
a[3]    // Some(four)
a[5]    // None
unwrap_or(a[0], 0) // 1
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // Some(value)
h[1]      // Some(one)
h[true]   // Some(yes)
h["missing"] // None
unwrap_or(h["key"], "") // "value"
```

Array subscripting, hash lookup, `first` and `last` always return an
Option, even when the value exists. Array indices accept the same
`[-len(a), len(a))` range as string indices and take O(1) time.
A negative integer hash key is just a key, not a position.
Non-Integer array indices and unhashable map keys are runtime diagnostics.
An explicitly stored None is a present payload: `[none()][0]` is Some(None),
while `[][0]` is None. For-in still iterates raw elements, not Options.

This is a breaking change from legacy direct-value lookups. Use
`is_some(a[i])` to test presence or `unwrap_or(a[i], fallback)` to obtain
a value. For nested indexing, handle each level explicitly, for example
`unwrap_or([[42]][0], [])[0]` returns Some(42). No automatic unwrapping
or truthiness-based presence check is added.

During the staged NULL migration, existing code or host-created containers
may still contain a legacy NULL. Looking up such a present payload reports
a diagnostic rather than manufacturing Some(NULL) or falsely returning None.
Use an explicit `none()` if absence is intentional. This transitional
boundary does not change array/hash construction, iteration or push.
`rest` returns a new array with the first element removed; empty and singleton
inputs both return an empty array.

### Built-in Functions

| Function | Description |
|----------|-------------|
| `type(value)` | Runtime type name as a string |
| `int(value)` / `float(value)` / `string(value)` | Explicit checked scalar conversions |
| `len(s)` | Length of string (Unicode-aware) or array |
| `split(s, sep)` | Split a string into an array of strings |
| `replace(s, old, new)` | Replace all non-overlapping matches |
| `trim(s)` | Trim surrounding Unicode whitespace |
| `upper(s)` / `lower(s)` | Simple Unicode case conversion |
| `some(value)` / `none()` | Construct an Option |
| `is_some(option)` | Test whether a value is present |
| `unwrap_or(option, fallback)` | Return the contained value or explicit fallback |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `print(...)` | Print values to the session's output stream |
| `args()` | Return the source file's command-line arguments as strings |
| `range(...)` | Lazy numeric range: `range(end)`, `range(start, end)`, or `range(start, end, step)` |

```monkey
let arr = [1, 2, 3];
len(arr)        // 3
first(arr)      // Some(1)
last(arr)       // Some(3)
first([])       // None
rest(arr)       // [2, 3]
rest([])        // []
push(arr, 4)    // [1, 2, 3, 4]

len("hello")    // 5
len("こんにちは")  // 5

print("Hello!", 42, true)
```

## Null compatibility and planned types

### Current interpreter behavior

There is no `null` literal or keyword; `null` remains an ordinary identifier.
The interpreter still returns a legacy internal null value for empty function
or block bodies, a false `if` without `else`, completed loops, and `print`.
Array/string indexing, missing hash keys, and empty `first` / `last` now
return explicit Options. `rest([])` and `rest([x])` return empty arrays.
Functions with no explicit `return` still return their last evaluated value.

This legacy value can be stored and passed to functions, but cannot be a hash
key. It compares equal to other internal null results, and unequal to every
other type. It and `false` are falsey; `0`, empty strings, and empty collections
are truthy. The REPL displays it as `null`. Runtime errors still propagate
immediately as diagnostics. These behaviors remain compatible during migration.

### Target design and staged migration

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
is non-null ordinary values: `Option<T>` represents absence, `Unit` represents
no meaningful result, and `Result<T, E>` represents a recoverable failure.
The runtime Option representation, string/array/hash lookup, and first/last
are implemented.
Unit, Result, static type checking and the remaining legacy NULL migrations
are **not implemented yet**.

| Current behavior | Target or decision for a follow-up task |
|------------------|-----------------------------------------|
| Empty bodies, `print`, completed loops | `Unit`; define its display and use in conditions |
| Empty `first` / `last`, missing hash keys | Option; present values are wrapped, missing values are None (#241) |
| Out-of-bounds indexing | String and array indexing return None; negative indices count from the end (#241) |
| `if` without `else` | Decide statement/`Unit` behavior versus value-returning expressions that require `else` or return `Option<T>` |
| `rest([])` | Returns an empty array (#241) |
| Runtime errors | Separate recoverable `Result` values from terminating diagnostics in [#210](https://github.com/smirror/monkey-go/issues/210) |

First, equality and the existing compatibility rules are fixed. Follow-up work
will introduce the runtime types and explicit handling one step at a time, with
migration examples and conformance tests for each changed API. A later static
checking stage must address types, exhaustive branching, and unhandled failures;
runtime `Option` / `Result` values alone do not prevent handling mistakes before
execution. The shared specification and conformance suite are tracked in
[#211](https://github.com/smirror/monkey-go/issues/211) and
[#212](https://github.com/smirror/monkey-go/issues/212).

## Source Locations

Tokens and parsed AST nodes retain a `token.Span` with a source name, the original
source text, and a half-open range `[Start, End)`. `Offset` is a zero-based UTF-8
byte offset; `Line` and `Column` are one-based, and columns count Unicode runes
(including a tab as one column). CRLF counts as one newline; lone CR and LF also
start a new line. EOF has a stable, zero-width span.

Use `lexer.NewWithFilename(filename, input)` to name a source; `lexer.New(input)`
remains available with an unnamed source. `Parser.Diagnostics()` returns syntax
errors with spans, while `Parser.Errors()` preserves the message-only API.
Unterminated strings and illegal characters are diagnosed instead of being
accepted or silently ending the input.

`ast.Node.Span()` covers the parsed expression or statement, including its
grouping/closing delimiters and a trailing semicolon when present. The node's
`Token.Span` still identifies its own literal, keyword, or operator. Sources are
immutable snapshots shared by nodes, so an earlier REPL definition keeps its
original text when later submissions are parsed. Manually constructed AST nodes
have an unknown (zero) span unless one is attached with `ast.SetSpan`.

## Diagnostics

Parser and runtime errors carry a kind, message, source span, and (for runtime
errors) the entered user-function call sites. `Parser.Errors()` and
`object.Error.Message`/`Inspect()` retain their message-only APIs. Use
`Parser.Diagnostics()` or `object.Error.Diagnostic()` for structured information,
and `diagnostic.Format` / `diagnostic.Write` to render it.

The command-line REPL writes diagnostics to stderr, and prompts/results to
stdout. `repl.Start(in, out)` retains combined output for compatibility;
`repl.StartWithErrorWriter(in, out, errOut)` separates diagnostics. The `print`
builtin uses the session's output writer in CLI, REPL and embedded execution.
Program input and a shared input-stream contract are tracked in #208.

Each complete REPL submission has a source name such as `<repl:1>`. A function
keeps the source that defined it, even when it is called by a later submission:

```text
>> let divide = fn(x) {
..   10 / x
.. };
fn(x){
(10 / x)
}
>> divide(0)
<repl:1>:2:6: runtime error: division by zero
  |   10 / x
  |      ^
  at divide (<repl:2>:1:1)
```

Frames run from the innermost call outward. Calls whose callee or arguments
failed before entry, calls with the wrong arity, and builtins do not add a user
function frame. The original error location is never replaced by an outer
statement's location. Syntax/runtime errors allow the REPL to continue;
input/output failures stop the session. Unfinished input at EOF is diagnosed by
the parser with its source location.

Locations use rune columns. ASCII source lines use a caret underline. Lines
containing non-ASCII text mark the offending range inline with `⟦` and `⟧`, for
example `"日本" ⟦+⟧ 1`. This works independently of terminal widths, including
emoji and combining sequences, and needs no external Unicode-width library.
An empty `⟦⟧` marks a zero-width position such as EOF. Tabs render as four spaces
and control characters are escaped. Multi-line ranges show their first line.
Hand-built ASTs without positions still produce message-only diagnostics.

The interpreter uses only the Go standard library. Tests additionally use rapid
for structured syntax generation and automatic shrinking of failing property
cases. Prefer the standard library and justify any future external module by a
concrete need.

## Feature
- [x] Unicode support
- [x] for-in loops
- [x] while loops
- [x] Syntax-template macros (`macro`, with ordinary call syntax)
- [x] logical operators

## Roadmap

### High Priority
- [x] Single-line comments (`//`)
- [x] Block comments (`/* */`)
- [x] Float type
- [x] Logical operators (`&&`, `||`)
- [x] Comparison operators (`<=`, `>=`)
- [x] Modulo operator (`%`)
- [x] `for-in` loops
- [x] `break` / `continue` within loops
- [x] `while` loops
- [x] Variable reassignment (`x = 10`)
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [ ] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`) with Option

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [ ] File I/O
- [ ] Explicit error handling (`Result`; migration tracked in #210)
- [ ] import / module system
- [ ] Standard input (`input()`)

# Reference

## main text

- [Writing An Interpreter In Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System For Monkey](https://interpreterbook.com/lost/)
- [Writing A Compiler In Go](https://compilerbook.com/)
- [monkey.org](https://monkeylang.org/)
- [official-code](https://interpreterbook.com/waiig_code_1.7.zip)

## subtext
- [kitasuke/monkey-go](https://github.com/kitasuke/monkey-go)
- [geovanisouza92/geo](https://github.com/geovanisouza92/geo)
- [skx/monkey](https://github.com/skx/monkey)
- [goby-lang/goby](https://github.com/goby-lang/goby)
- [prologic/monkey-lang](https://git.mills.io/prologic/monkey-lang)
- [newenclave/mico](https://github.com/newenclave/mico)
- [oldjun/pi](https://github.com/oldjun/pi)
- [ghost-language/ghost](https://github.com/ghost-language/ghost)
- [chrispine/crisp](https://github.com/chrispine/crisp)
- [langur](https://langurlang.org/)
- `*`[ludwigLanguage/ludwig](https://github.com/ludwigLanguage/ludwig)
- `*`[Flipez/rocket-lang](https://github.com/Flipez/rocket-lang)

`*` mean to be careful with license what uncertain or rigid.
 -fuzz='^FuzzArrayIndex```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
```

### Integers

```monkey
let a = 10;
let b = 3;
a + b  // 13
a - b  // 7
a * b  // 30
a / b  // 3
a % b  // 1
a < b  // false
a <= b // false
a > b  // true
a >= b // true
a == b // false
a != b // true
```

Integer arithmetic uses signed 64-bit values. Division by zero and overflow
(in addition, subtraction, multiplication, division, or unary minus) return
a Monkey runtime error rather than panicking or silently wrapping. Division
truncates toward zero.

`%` computes an integer remainder using the same truncation rule as division.
A nonzero remainder has the left operand's sign: `-5 % 3` is `-2`, while
`5 % -3` is `2`. A zero divisor returns `modulo by zero`. The remainder of
`MinInt64 % -1` is safely `0`, even though `MinInt64 / -1` returns an overflow
error. These remainder rules follow the [Go integer operator specification](https://go.dev/ref/spec#Integer_operators).

`%` requires integer operands. Ordered comparisons accept integers and floats,
but reject strings, booleans, and other types. Comparisons return a Boolean and
are binary: write `a <= b && b <= c`, rather than chaining `a <= b <= c`.

### Floats

```monkey
let x = 3.14;
let y = 1.25e-3;
2 + 0.5       // 2.5
5 / 2.0       // 2.5 (5 / 2 is still integer division: 2)
1 == 1.0      // true
9007199254740993 > 9007199254740992.0 // true
```

Floats use IEEE 754 binary64 (`float64`). A decimal literal consists of digits
with a fractional part (`.` followed by digits), an exponent (`e` or `E`,
optional sign, then digits), or both. A sign before the literal is a unary
operator. `.5` and `1.` are not accepted; write `0.5` and `1.0`.

- `+`, `-`, `*`, `/` produce Float when either operand is Float; the integer
  operand is converted to binary64, which may round large integers (not all
  integers beyond 2^53 are exactly representable). Integer-only operations
  retain their existing checked int64 semantics. `%` remains integer-only.
- Equality and ordered comparisons between Integer and Float compare the exact
  represented numeric values without rounding the integer to binary64. Float
  equality is exact, not approximate (`0.1 + 0.2 != 0.3`). Both signed zeros
  compare equal; Float zero is truthy, like Integer zero.
- Decimal parsing and floating arithmetic round to nearest (ties to even).
  Literal overflow is a syntax diagnostic; non-finite arithmetic results are
  runtime errors. Division by either signed zero is an error. Subnormal values
  and underflow to signed zero are allowed. NaN and infinity are not language
  values. REPL output uses shortest round-tripping decimal notation, adding
  `.0` when needed to retain Float syntax.
- Float values are not hash keys or array indices. `range()` remains
  integer-only. Explicit conversions use the functions below.

### Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, or legacy `NULL`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Legacy internal NULL or other types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime errors, not NULL results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and the legacy NULL value are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. Builtins share the engine-independent
`object.BuiltinFunction` contract in the `builtin` package.

### Operator Precedence

Binary operators are listed from highest to lowest precedence. Operators on
the same row associate left to right, except assignment, which associates
right to left. Function calls, indexing, and unary operators bind more tightly
than these binary operators; parentheses can override the grouping.

| Operators | Meaning |
|-----------|---------|
| `*`, `/`, `%` | Multiplication, division, remainder |
| `+`, `-` | Addition, subtraction |
| `<`, `<=`, `>`, `>=` | Ordered comparisons |
| `==`, `!=` | Equality comparisons |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `=`, `+=`, `-=`, `*=`, `/=` | Assignment |

For example, `20 % 6 * 3` evaluates to `6`, and `1 + 2 <= 7 % 4` evaluates
to `true`.

### Compound assignment

```monkey
let x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy parameter
is forced once and updated locally, not in the caller. A missing binding
fails before evaluating the right-hand side. Errors and control-flow exits
prevent the final store but do not roll back earlier side effects. Index
assignment and `%=` are not part of this feature.

### Booleans

```monkey
true
false
!true  // false
true == false  // false
true != false  // true
true && false  // false
true || false  // true
```

`&&` and `||` use short-circuit evaluation: the right-hand expression is
only evaluated when needed. `&&` has higher precedence than `||`, and both
operators return a Boolean (`true` or `false`), not the original operand.

### Strings

Strings support Unicode (including multibyte characters). Double-quoted strings
decode five escapes: `\n`, `\t`, `\r`, `\\`, and `\"`.
Unknown escapes are syntax errors, not silent substitutions. Raw newlines in
quoted strings remain supported. The lexer retains the full raw source span
while the token value contains the decoded string. Equality and hash keys
operate on the decoded contents, without Unicode normalization.

```monkey
let s = "Hello, World!";
let greeting = "こんにちは";
s + " Goodbye!"  // concatenation
"こんにちは"[1]   // Some(ん)
"日🙂本"[1]       // Some(🙂)
"日🙂本"[3]       // None
"abc"[-1]         // Some(c)
"abc"[-3]         // Some(a)
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return an Option
containing a one-code-point String, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns `Some(character)`; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map lookups use the same Option contract. Array indices
also accept negative positions; hash maps treat negative integers as keys.

### String functions

```monkey
split("a,,b", ",")           // ["a", "", "b"]
split("日本🙂", "")          // ["日", "本", "🙂"]
replace("猫と猫", "猫", "犬") // "犬と犬"
trim("  text  ")             // "text"
upper("école")               // "ÉCOLE"
lower("ÉCOLE")               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `split(s, sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `split("", "")` returns an empty array.
`replace(s, old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`trim(s)` removes leading and trailing Unicode whitespace.
`upper(s)` and `lower(s)` use locale-independent simple Unicode case
mapping (Go's standard library); they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### Option values

```monkey
let ch = "日本"[1];        // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or("日本"[2], "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some` rejects the legacy NULL value; `some(none())` remains a distinct
present nested Option. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`; static
`Option<T>` checking and exhaustive pattern matching are not implemented.

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays, hashes, functions, builtins, or ranges | `true` only for the same object; contents are not compared recursively |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Legacy internal null values | The same internal null singleton compares equal |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // false
let a = [1];
let b = a;
a == b               // true
range(3) == range(3)  // false
```

### If / Else

```monkey
if (x > 5) {
    x
} else {
    0
}
```

`if` is an expression and returns a value.

### For Loops

Monkey supports one form of for loop: `for name in iterable { ... }`.
The body must be enclosed in `{}`. The iterable can be a range, an array,
or an expression that evaluates to one of them.

```monkey
for i in range(2, 10) {
    print(i);
}
// prints 2, 3, ... 9

for value in [10, 20, 30] {
    print(value);
}
```

`range(end)`, `range(start, end)`, and `range(start, end, step)` take
integer arguments. The stop value is exclusive; the default step is 1,
and step cannot be zero. Negative steps iterate downward. Ranges are
lazy and do not allocate an array.

The loop variable belongs to a loop-local scope, so an outer variable
with the same name is not overwritten. Assignments to other variables
in outer scopes still work. A loop produces `null`; `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let n = 0;
let total = 0;
while n < 5 {
    n = n + 1;
    if (n == 2) { continue; }
    total = total + n;
}
total // 13: 1 + 3 + 4 + 5
```

The condition is evaluated before the first iteration and again before each
later iteration, including after `continue`. A false initial condition skips
the body. `break` exits without another condition evaluation. Conditions use
the same truthiness as `if`: `false` and the existing null value are false;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
loop-local child scope, created once and reused across iterations, just as in
`for`. A `let` inside the body stays in that child scope: later body executions
can see it, but the condition and code after the loop cannot. Assignment to an
existing outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let total = 0;
for i in range(1, 8) {
    if (i == 2) { continue; }
    if (i == 5) { break; }
    total = total + i;
}
total // 8: 1 + 3 + 4
```

Loop control applies only within the current function. A function declared or
called inside a loop cannot use `break` or `continue` to affect its caller's
loop; it may use them in a loop of its own. Use outside a loop is a syntax
error, including code in a nested function. The evaluator also rejects invalid
control in ASTs supplied directly by a host, preserving its source location.

`break` and `continue` take no value or label. The trailing semicolon may be
omitted before a newline, a closing brace, or EOF. A control statement stops
evaluation immediately, including when it occurs inside an `if` expression
used as an argument or assignment value. `return` and errors still propagate
through loops without being consumed.

A loop's control context covers its body. Its iterable (`for`) or condition
(`while`) is outside that context. If such an expression contains control
inside an `if` block, that control belongs to an enclosing loop body, if any;
otherwise it is a syntax error.

Single-line `//` comments end at the next newline. Block comments `/* ... */`
can span lines and nest (for example, `/* outer /* inner */ outer */`).
Comment markers inside strings are literal text; quotes and `//` inside a
block comment have no special meaning. An unfinished block comment is a located
syntax diagnostic at EOF. The REPL continues reading until the comment closes.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns `null`.


```monkey
let factorial = fn(n) {
    if (n == 0) {
        1
    } else {
        n * factorial(n - 1)
    }
};
```

### Lazy function parameters (call by name)

Function arguments are evaluated left to right by default, before the function
body runs. Prefix a parameter with `lazy` to defer evaluation of its argument
until the parameter is read. Every read evaluates the expression again (call
by name, not memoized call by need). An unused argument is never evaluated.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0)  // 42

let n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // null; no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression is evaluated in its original caller environment, not
the callee's local scope, and observes changes to captured bindings. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Assigning to a lazy parameter replaces its
local binding; it does not assign back to the caller's expression.

A deferred expression has a control-flow boundary: its own `return` completes
that expression, and an escaping `break` or `continue` produces a runtime
error instead of controlling the forcing function's loops.

`lazy` is contextual: `fn(lazy x)` declares a by-name parameter, while
`fn(lazy)` declares an ordinary parameter called lazy. Builtins and macros
keep their existing semantics. Macros are expanded before runtime, including
macro calls within lazy arguments; lazy evaluation only defers execution, not
macro expansion. Unlike macro substitution, it does not rewrite caller syntax.

### Macros (experimental)

The body of a `macro` is a syntax template. Before runtime evaluation, each
macro call substitutes its argument expressions for uses of the corresponding
parameters in that template. Calls use the same `name(arguments)` syntax as
ordinary functions.

```monkey
let twice = macro(x) { x + x; };
twice(3 + 1)  // expands to ((3 + 1) + (3 + 1)), yielding 8

let reverse = macro(a, b) { b - a; };
reverse(2 + 2, 10 - 5)  // evaluates (10 - 5) - (2 + 2), yielding 1
```

Arguments are syntax, so their evaluation depends on where the template uses
them. An unused argument is neither expanded nor evaluated. An argument used
twice is evaluated twice when both occurrences run. Runtime control flow still
applies: an expression in an untaken `if` branch is not evaluated.

```monkey
let ignore = macro(unused) { 42; };
ignore(missing)  // 42; missing is never evaluated

let counter = 0;
twice(counter = counter + 1)  // 3; counter is incremented twice and ends at 2
```

Templates can contain multiple statements, `if`, `for`, and `fn`. A `return`
exits the enclosing caller function; the macro does not introduce a separate
function call boundary. Argument evaluation and control flow are independent
of the name-resolution rules below.

Loops written inside a template support `break` and `continue`. These keywords
must belong to a loop in the parsed source: a template cannot contain a bare
`break` or `continue` that relies on a loop at its eventual call site. Control
inside a caller-supplied argument passes through macro expansion and affects
the innermost loop where that argument is inserted. If a template inserts it
inside a function, it cannot cross that function's boundary to control an outer
loop.

#### Hygienic names

Names introduced by a template are private to that expansion. Argument syntax
keeps its original name-resolution context, including through nested macro
calls. Internal names do not capture caller variables or escape into the
caller's namespace:

```monkey
let temp = 10;
let addOne = macro(value) { let temp = 1; value + temp; };
addOne(temp)  // 11
temp          // still 10
```

Free names in the template resolve at the definition site. Macro declarations
are currently top-level only, so this means the runtime session's top-level
environment, followed by builtins. A caller's local variable cannot replace a
template's helper function or builtin. Values are looked up at runtime, rather
than frozen when the macro is defined:

```monkey
let offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` still updates the same template scope, while functions and loops
have their usual child scopes. None of this adds a return or loop-control
boundary. Internally, identifiers carry syntax contexts; their displayed names
and source locations are unchanged.

#### Explicit identifier parameters

Use `name: ident` when a macro should deliberately refer to or declare a name
supplied by its caller. The argument must be an identifier, not an expression
or string. It is substituted in references **and binding positions** (`let`,
function parameters, and loop variables), keeping the supplied name's context:

```monkey
let remember = macro(name: ident, value) { let name = value; name + 1; };
remember(saved, 40)  // 41
saved                // 40; explicitly declared in the caller's scope

let increment = macro(target: ident) { target = target + 1; };
let calculate = fn(local) { increment(local); local; };
calculate(7)  // 8; explicitly updates the caller's local binding
```

The annotation describes the argument's syntax, not a runtime type. Other
parameters remain ordinary expression templates. Identifier arguments are
validated even if unused; unused expression arguments remain unexpanded and
unevaluated. `ident` is not a reserved word, and function parameter declarations
do not accept this annotation. Macro parameter names must be distinct.

Macros persist between REPL inputs and are not runtime function values.
Expression-parameter substitution respects bindings introduced by `let`,
function parameters, and loop variables. Expansion performs syntax substitution
only; there is no expansion-time evaluation of arithmetic, conditions, or
helper functions.

Binding analysis follows the syntax being expanded. A declaration within an
`if` branch shadows template parameters and macro names within that branch;
neither branch is executed to decide bindings after the conditional. Runtime
bindings from earlier REPL inputs are also outside this analysis. Use distinct
names for macros and runtime values, and avoid conditionally rebinding template
parameters or macro names.

Hygiene changes the previous implicit sharing behavior: replace a template's
exported `let saved = ...` with an identifier parameter, and pass caller-local
dependencies as arguments instead of relying on free names. Ordinary
`macro(...) { ... }` definitions and calls keep their syntax.

For code using the still older `quote` / `unquote` macro syntax, remove the
wrappers when migrating a template:

```monkey
// Before: obsolete syntax
let twice = macro(x) { quote(unquote(x) + unquote(x)); };

// After
let twice = macro(x) { x + x; };
```

`quote` and `unquote` no longer have special behavior. They are ordinary
identifiers and can be used as names for user-defined functions.

Incorrect argument counts, non-identifier arguments for `: ident` parameters,
and the 32-level nested expansion limit produce macro expansion errors.
Errors in the expanded body, such as division by zero,
are runtime errors. Both use the REPL diagnostic stream, and the REPL can
accept another submission afterward. Template nodes retain the definition's
source locations, substituted arguments retain their caller's source, and
runtime diagnostics include the macro call site. Expansion does not overwrite
the locations in a reusable definition.

For embedding, `evaluator.ExpandMacros` still returns `(ast.Node, error)`.
An `*evaluator.MacroExpansionError` exposes `Diagnostic()` with kind `macro`,
while its `Error()` method preserves the message-only form.

### Return

```monkey
let earlyReturn = fn(x) {
    if (x > 10) {
        return x;
    }
    x * 2
};
```

### Arrays

```monkey
let a = [1, 2, 3, "four", true];
a[0]    // Some(1)
a[-1]   // Some(true)
a[3]    // Some(four)
a[5]    // None
unwrap_or(a[0], 0) // 1
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // Some(value)
h[1]      // Some(one)
h[true]   // Some(yes)
h["missing"] // None
unwrap_or(h["key"], "") // "value"
```

Array subscripting, hash lookup, `first` and `last` always return an
Option, even when the value exists. Array indices accept the same
`[-len(a), len(a))` range as string indices and take O(1) time.
A negative integer hash key is just a key, not a position.
Non-Integer array indices and unhashable map keys are runtime diagnostics.
An explicitly stored None is a present payload: `[none()][0]` is Some(None),
while `[][0]` is None. For-in still iterates raw elements, not Options.

This is a breaking change from legacy direct-value lookups. Use
`is_some(a[i])` to test presence or `unwrap_or(a[i], fallback)` to obtain
a value. For nested indexing, handle each level explicitly, for example
`unwrap_or([[42]][0], [])[0]` returns Some(42). No automatic unwrapping
or truthiness-based presence check is added.

During the staged NULL migration, existing code or host-created containers
may still contain a legacy NULL. Looking up such a present payload reports
a diagnostic rather than manufacturing Some(NULL) or falsely returning None.
Use an explicit `none()` if absence is intentional. This transitional
boundary does not change array/hash construction, iteration or push.
`rest` returns a new array with the first element removed; empty and singleton
inputs both return an empty array.

### Built-in Functions

| Function | Description |
|----------|-------------|
| `type(value)` | Runtime type name as a string |
| `int(value)` / `float(value)` / `string(value)` | Explicit checked scalar conversions |
| `len(s)` | Length of string (Unicode-aware) or array |
| `split(s, sep)` | Split a string into an array of strings |
| `replace(s, old, new)` | Replace all non-overlapping matches |
| `trim(s)` | Trim surrounding Unicode whitespace |
| `upper(s)` / `lower(s)` | Simple Unicode case conversion |
| `some(value)` / `none()` | Construct an Option |
| `is_some(option)` | Test whether a value is present |
| `unwrap_or(option, fallback)` | Return the contained value or explicit fallback |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `print(...)` | Print values to the session's output stream |
| `args()` | Return the source file's command-line arguments as strings |
| `range(...)` | Lazy numeric range: `range(end)`, `range(start, end)`, or `range(start, end, step)` |

```monkey
let arr = [1, 2, 3];
len(arr)        // 3
first(arr)      // Some(1)
last(arr)       // Some(3)
first([])       // None
rest(arr)       // [2, 3]
rest([])        // []
push(arr, 4)    // [1, 2, 3, 4]

len("hello")    // 5
len("こんにちは")  // 5

print("Hello!", 42, true)
```

## Null compatibility and planned types

### Current interpreter behavior

There is no `null` literal or keyword; `null` remains an ordinary identifier.
The interpreter still returns a legacy internal null value for empty function
or block bodies, a false `if` without `else`, completed loops, and `print`.
Array/string indexing, missing hash keys, and empty `first` / `last` now
return explicit Options. `rest([])` and `rest([x])` return empty arrays.
Functions with no explicit `return` still return their last evaluated value.

This legacy value can be stored and passed to functions, but cannot be a hash
key. It compares equal to other internal null results, and unequal to every
other type. It and `false` are falsey; `0`, empty strings, and empty collections
are truthy. The REPL displays it as `null`. Runtime errors still propagate
immediately as diagnostics. These behaviors remain compatible during migration.

### Target design and staged migration

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
is non-null ordinary values: `Option<T>` represents absence, `Unit` represents
no meaningful result, and `Result<T, E>` represents a recoverable failure.
The runtime Option representation, string/array/hash lookup, and first/last
are implemented.
Unit, Result, static type checking and the remaining legacy NULL migrations
are **not implemented yet**.

| Current behavior | Target or decision for a follow-up task |
|------------------|-----------------------------------------|
| Empty bodies, `print`, completed loops | `Unit`; define its display and use in conditions |
| Empty `first` / `last`, missing hash keys | Option; present values are wrapped, missing values are None (#241) |
| Out-of-bounds indexing | String and array indexing return None; negative indices count from the end (#241) |
| `if` without `else` | Decide statement/`Unit` behavior versus value-returning expressions that require `else` or return `Option<T>` |
| `rest([])` | Returns an empty array (#241) |
| Runtime errors | Separate recoverable `Result` values from terminating diagnostics in [#210](https://github.com/smirror/monkey-go/issues/210) |

First, equality and the existing compatibility rules are fixed. Follow-up work
will introduce the runtime types and explicit handling one step at a time, with
migration examples and conformance tests for each changed API. A later static
checking stage must address types, exhaustive branching, and unhandled failures;
runtime `Option` / `Result` values alone do not prevent handling mistakes before
execution. The shared specification and conformance suite are tracked in
[#211](https://github.com/smirror/monkey-go/issues/211) and
[#212](https://github.com/smirror/monkey-go/issues/212).

## Source Locations

Tokens and parsed AST nodes retain a `token.Span` with a source name, the original
source text, and a half-open range `[Start, End)`. `Offset` is a zero-based UTF-8
byte offset; `Line` and `Column` are one-based, and columns count Unicode runes
(including a tab as one column). CRLF counts as one newline; lone CR and LF also
start a new line. EOF has a stable, zero-width span.

Use `lexer.NewWithFilename(filename, input)` to name a source; `lexer.New(input)`
remains available with an unnamed source. `Parser.Diagnostics()` returns syntax
errors with spans, while `Parser.Errors()` preserves the message-only API.
Unterminated strings and illegal characters are diagnosed instead of being
accepted or silently ending the input.

`ast.Node.Span()` covers the parsed expression or statement, including its
grouping/closing delimiters and a trailing semicolon when present. The node's
`Token.Span` still identifies its own literal, keyword, or operator. Sources are
immutable snapshots shared by nodes, so an earlier REPL definition keeps its
original text when later submissions are parsed. Manually constructed AST nodes
have an unknown (zero) span unless one is attached with `ast.SetSpan`.

## Diagnostics

Parser and runtime errors carry a kind, message, source span, and (for runtime
errors) the entered user-function call sites. `Parser.Errors()` and
`object.Error.Message`/`Inspect()` retain their message-only APIs. Use
`Parser.Diagnostics()` or `object.Error.Diagnostic()` for structured information,
and `diagnostic.Format` / `diagnostic.Write` to render it.

The command-line REPL writes diagnostics to stderr, and prompts/results to
stdout. `repl.Start(in, out)` retains combined output for compatibility;
`repl.StartWithErrorWriter(in, out, errOut)` separates diagnostics. The `print`
builtin uses the session's output writer in CLI, REPL and embedded execution.
Program input and a shared input-stream contract are tracked in #208.

Each complete REPL submission has a source name such as `<repl:1>`. A function
keeps the source that defined it, even when it is called by a later submission:

```text
>> let divide = fn(x) {
..   10 / x
.. };
fn(x){
(10 / x)
}
>> divide(0)
<repl:1>:2:6: runtime error: division by zero
  |   10 / x
  |      ^
  at divide (<repl:2>:1:1)
```

Frames run from the innermost call outward. Calls whose callee or arguments
failed before entry, calls with the wrong arity, and builtins do not add a user
function frame. The original error location is never replaced by an outer
statement's location. Syntax/runtime errors allow the REPL to continue;
input/output failures stop the session. Unfinished input at EOF is diagnosed by
the parser with its source location.

Locations use rune columns. ASCII source lines use a caret underline. Lines
containing non-ASCII text mark the offending range inline with `⟦` and `⟧`, for
example `"日本" ⟦+⟧ 1`. This works independently of terminal widths, including
emoji and combining sequences, and needs no external Unicode-width library.
An empty `⟦⟧` marks a zero-width position such as EOF. Tabs render as four spaces
and control characters are escaped. Multi-line ranges show their first line.
Hand-built ASTs without positions still produce message-only diagnostics.

The interpreter uses only the Go standard library. Tests additionally use rapid
for structured syntax generation and automatic shrinking of failing property
cases. Prefer the standard library and justify any future external module by a
concrete need.

## Feature
- [x] Unicode support
- [x] for-in loops
- [x] while loops
- [x] Syntax-template macros (`macro`, with ordinary call syntax)
- [x] logical operators

## Roadmap

### High Priority
- [x] Single-line comments (`//`)
- [x] Block comments (`/* */`)
- [x] Float type
- [x] Logical operators (`&&`, `||`)
- [x] Comparison operators (`<=`, `>=`)
- [x] Modulo operator (`%`)
- [x] `for-in` loops
- [x] `break` / `continue` within loops
- [x] `while` loops
- [x] Variable reassignment (`x = 10`)
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [ ] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`) with Option

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [ ] File I/O
- [ ] Explicit error handling (`Result`; migration tracked in #210)
- [ ] import / module system
- [ ] Standard input (`input()`)

# Reference

## main text

- [Writing An Interpreter In Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System For Monkey](https://interpreterbook.com/lost/)
- [Writing A Compiler In Go](https://compilerbook.com/)
- [monkey.org](https://monkeylang.org/)
- [official-code](https://interpreterbook.com/waiig_code_1.7.zip)

## subtext
- [kitasuke/monkey-go](https://github.com/kitasuke/monkey-go)
- [geovanisouza92/geo](https://github.com/geovanisouza92/geo)
- [skx/monkey](https://github.com/skx/monkey)
- [goby-lang/goby](https://github.com/goby-lang/goby)
- [prologic/monkey-lang](https://git.mills.io/prologic/monkey-lang)
- [newenclave/mico](https://github.com/newenclave/mico)
- [oldjun/pi](https://github.com/oldjun/pi)
- [ghost-language/ghost](https://github.com/ghost-language/ghost)
- [chrispine/crisp](https://github.com/chrispine/crisp)
- [langur](https://langurlang.org/)
- `*`[ludwigLanguage/ludwig](https://github.com/ludwigLanguage/ludwig)
- `*`[Flipez/rocket-lang](https://github.com/Flipez/rocket-lang)

`*` mean to be careful with license what uncertain or rigid.
 -fuzztime=30s -parallel=2
```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
```

### Integers

```monkey
let a = 10;
let b = 3;
a + b  // 13
a - b  // 7
a * b  // 30
a / b  // 3
a % b  // 1
a < b  // false
a <= b // false
a > b  // true
a >= b // true
a == b // false
a != b // true
```

Integer arithmetic uses signed 64-bit values. Division by zero and overflow
(in addition, subtraction, multiplication, division, or unary minus) return
a Monkey runtime error rather than panicking or silently wrapping. Division
truncates toward zero.

`%` computes an integer remainder using the same truncation rule as division.
A nonzero remainder has the left operand's sign: `-5 % 3` is `-2`, while
`5 % -3` is `2`. A zero divisor returns `modulo by zero`. The remainder of
`MinInt64 % -1` is safely `0`, even though `MinInt64 / -1` returns an overflow
error. These remainder rules follow the [Go integer operator specification](https://go.dev/ref/spec#Integer_operators).

`%` requires integer operands. Ordered comparisons accept integers and floats,
but reject strings, booleans, and other types. Comparisons return a Boolean and
are binary: write `a <= b && b <= c`, rather than chaining `a <= b <= c`.

### Floats

```monkey
let x = 3.14;
let y = 1.25e-3;
2 + 0.5       // 2.5
5 / 2.0       // 2.5 (5 / 2 is still integer division: 2)
1 == 1.0      // true
9007199254740993 > 9007199254740992.0 // true
```

Floats use IEEE 754 binary64 (`float64`). A decimal literal consists of digits
with a fractional part (`.` followed by digits), an exponent (`e` or `E`,
optional sign, then digits), or both. A sign before the literal is a unary
operator. `.5` and `1.` are not accepted; write `0.5` and `1.0`.

- `+`, `-`, `*`, `/` produce Float when either operand is Float; the integer
  operand is converted to binary64, which may round large integers (not all
  integers beyond 2^53 are exactly representable). Integer-only operations
  retain their existing checked int64 semantics. `%` remains integer-only.
- Equality and ordered comparisons between Integer and Float compare the exact
  represented numeric values without rounding the integer to binary64. Float
  equality is exact, not approximate (`0.1 + 0.2 != 0.3`). Both signed zeros
  compare equal; Float zero is truthy, like Integer zero.
- Decimal parsing and floating arithmetic round to nearest (ties to even).
  Literal overflow is a syntax diagnostic; non-finite arithmetic results are
  runtime errors. Division by either signed zero is an error. Subnormal values
  and underflow to signed zero are allowed. NaN and infinity are not language
  values. REPL output uses shortest round-tripping decimal notation, adding
  `.0` when needed to retain Float syntax.
- Float values are not hash keys or array indices. `range()` remains
  integer-only. Explicit conversions use the functions below.

### Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, or legacy `NULL`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Legacy internal NULL or other types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime errors, not NULL results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and the legacy NULL value are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. Builtins share the engine-independent
`object.BuiltinFunction` contract in the `builtin` package.

### Operator Precedence

Binary operators are listed from highest to lowest precedence. Operators on
the same row associate left to right, except assignment, which associates
right to left. Function calls, indexing, and unary operators bind more tightly
than these binary operators; parentheses can override the grouping.

| Operators | Meaning |
|-----------|---------|
| `*`, `/`, `%` | Multiplication, division, remainder |
| `+`, `-` | Addition, subtraction |
| `<`, `<=`, `>`, `>=` | Ordered comparisons |
| `==`, `!=` | Equality comparisons |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `=`, `+=`, `-=`, `*=`, `/=` | Assignment |

For example, `20 % 6 * 3` evaluates to `6`, and `1 + 2 <= 7 % 4` evaluates
to `true`.

### Compound assignment

```monkey
let x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy parameter
is forced once and updated locally, not in the caller. A missing binding
fails before evaluating the right-hand side. Errors and control-flow exits
prevent the final store but do not roll back earlier side effects. Index
assignment and `%=` are not part of this feature.

### Booleans

```monkey
true
false
!true  // false
true == false  // false
true != false  // true
true && false  // false
true || false  // true
```

`&&` and `||` use short-circuit evaluation: the right-hand expression is
only evaluated when needed. `&&` has higher precedence than `||`, and both
operators return a Boolean (`true` or `false`), not the original operand.

### Strings

Strings support Unicode (including multibyte characters). Double-quoted strings
decode five escapes: `\n`, `\t`, `\r`, `\\`, and `\"`.
Unknown escapes are syntax errors, not silent substitutions. Raw newlines in
quoted strings remain supported. The lexer retains the full raw source span
while the token value contains the decoded string. Equality and hash keys
operate on the decoded contents, without Unicode normalization.

```monkey
let s = "Hello, World!";
let greeting = "こんにちは";
s + " Goodbye!"  // concatenation
"こんにちは"[1]   // Some(ん)
"日🙂本"[1]       // Some(🙂)
"日🙂本"[3]       // None
"abc"[-1]         // Some(c)
"abc"[-3]         // Some(a)
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return an Option
containing a one-code-point String, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns `Some(character)`; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map lookups use the same Option contract. Array indices
also accept negative positions; hash maps treat negative integers as keys.

### String functions

```monkey
split("a,,b", ",")           // ["a", "", "b"]
split("日本🙂", "")          // ["日", "本", "🙂"]
replace("猫と猫", "猫", "犬") // "犬と犬"
trim("  text  ")             // "text"
upper("école")               // "ÉCOLE"
lower("ÉCOLE")               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `split(s, sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `split("", "")` returns an empty array.
`replace(s, old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`trim(s)` removes leading and trailing Unicode whitespace.
`upper(s)` and `lower(s)` use locale-independent simple Unicode case
mapping (Go's standard library); they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### Option values

```monkey
let ch = "日本"[1];        // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or("日本"[2], "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some` rejects the legacy NULL value; `some(none())` remains a distinct
present nested Option. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`; static
`Option<T>` checking and exhaustive pattern matching are not implemented.

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays, hashes, functions, builtins, or ranges | `true` only for the same object; contents are not compared recursively |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Legacy internal null values | The same internal null singleton compares equal |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // false
let a = [1];
let b = a;
a == b               // true
range(3) == range(3)  // false
```

### If / Else

```monkey
if (x > 5) {
    x
} else {
    0
}
```

`if` is an expression and returns a value.

### For Loops

Monkey supports one form of for loop: `for name in iterable { ... }`.
The body must be enclosed in `{}`. The iterable can be a range, an array,
or an expression that evaluates to one of them.

```monkey
for i in range(2, 10) {
    print(i);
}
// prints 2, 3, ... 9

for value in [10, 20, 30] {
    print(value);
}
```

`range(end)`, `range(start, end)`, and `range(start, end, step)` take
integer arguments. The stop value is exclusive; the default step is 1,
and step cannot be zero. Negative steps iterate downward. Ranges are
lazy and do not allocate an array.

The loop variable belongs to a loop-local scope, so an outer variable
with the same name is not overwritten. Assignments to other variables
in outer scopes still work. A loop produces `null`; `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let n = 0;
let total = 0;
while n < 5 {
    n = n + 1;
    if (n == 2) { continue; }
    total = total + n;
}
total // 13: 1 + 3 + 4 + 5
```

The condition is evaluated before the first iteration and again before each
later iteration, including after `continue`. A false initial condition skips
the body. `break` exits without another condition evaluation. Conditions use
the same truthiness as `if`: `false` and the existing null value are false;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
loop-local child scope, created once and reused across iterations, just as in
`for`. A `let` inside the body stays in that child scope: later body executions
can see it, but the condition and code after the loop cannot. Assignment to an
existing outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let total = 0;
for i in range(1, 8) {
    if (i == 2) { continue; }
    if (i == 5) { break; }
    total = total + i;
}
total // 8: 1 + 3 + 4
```

Loop control applies only within the current function. A function declared or
called inside a loop cannot use `break` or `continue` to affect its caller's
loop; it may use them in a loop of its own. Use outside a loop is a syntax
error, including code in a nested function. The evaluator also rejects invalid
control in ASTs supplied directly by a host, preserving its source location.

`break` and `continue` take no value or label. The trailing semicolon may be
omitted before a newline, a closing brace, or EOF. A control statement stops
evaluation immediately, including when it occurs inside an `if` expression
used as an argument or assignment value. `return` and errors still propagate
through loops without being consumed.

A loop's control context covers its body. Its iterable (`for`) or condition
(`while`) is outside that context. If such an expression contains control
inside an `if` block, that control belongs to an enclosing loop body, if any;
otherwise it is a syntax error.

Single-line `//` comments end at the next newline. Block comments `/* ... */`
can span lines and nest (for example, `/* outer /* inner */ outer */`).
Comment markers inside strings are literal text; quotes and `//` inside a
block comment have no special meaning. An unfinished block comment is a located
syntax diagnostic at EOF. The REPL continues reading until the comment closes.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns `null`.


```monkey
let factorial = fn(n) {
    if (n == 0) {
        1
    } else {
        n * factorial(n - 1)
    }
};
```

### Lazy function parameters (call by name)

Function arguments are evaluated left to right by default, before the function
body runs. Prefix a parameter with `lazy` to defer evaluation of its argument
until the parameter is read. Every read evaluates the expression again (call
by name, not memoized call by need). An unused argument is never evaluated.

```monkey
let ignore = fn(lazy x) { 42 };
ignore(1 / 0)  // 42

let n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // null; no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression is evaluated in its original caller environment, not
the callee's local scope, and observes changes to captured bindings. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Assigning to a lazy parameter replaces its
local binding; it does not assign back to the caller's expression.

A deferred expression has a control-flow boundary: its own `return` completes
that expression, and an escaping `break` or `continue` produces a runtime
error instead of controlling the forcing function's loops.

`lazy` is contextual: `fn(lazy x)` declares a by-name parameter, while
`fn(lazy)` declares an ordinary parameter called lazy. Builtins and macros
keep their existing semantics. Macros are expanded before runtime, including
macro calls within lazy arguments; lazy evaluation only defers execution, not
macro expansion. Unlike macro substitution, it does not rewrite caller syntax.

### Macros (experimental)

The body of a `macro` is a syntax template. Before runtime evaluation, each
macro call substitutes its argument expressions for uses of the corresponding
parameters in that template. Calls use the same `name(arguments)` syntax as
ordinary functions.

```monkey
let twice = macro(x) { x + x; };
twice(3 + 1)  // expands to ((3 + 1) + (3 + 1)), yielding 8

let reverse = macro(a, b) { b - a; };
reverse(2 + 2, 10 - 5)  // evaluates (10 - 5) - (2 + 2), yielding 1
```

Arguments are syntax, so their evaluation depends on where the template uses
them. An unused argument is neither expanded nor evaluated. An argument used
twice is evaluated twice when both occurrences run. Runtime control flow still
applies: an expression in an untaken `if` branch is not evaluated.

```monkey
let ignore = macro(unused) { 42; };
ignore(missing)  // 42; missing is never evaluated

let counter = 0;
twice(counter = counter + 1)  // 3; counter is incremented twice and ends at 2
```

Templates can contain multiple statements, `if`, `for`, and `fn`. A `return`
exits the enclosing caller function; the macro does not introduce a separate
function call boundary. Argument evaluation and control flow are independent
of the name-resolution rules below.

Loops written inside a template support `break` and `continue`. These keywords
must belong to a loop in the parsed source: a template cannot contain a bare
`break` or `continue` that relies on a loop at its eventual call site. Control
inside a caller-supplied argument passes through macro expansion and affects
the innermost loop where that argument is inserted. If a template inserts it
inside a function, it cannot cross that function's boundary to control an outer
loop.

#### Hygienic names

Names introduced by a template are private to that expansion. Argument syntax
keeps its original name-resolution context, including through nested macro
calls. Internal names do not capture caller variables or escape into the
caller's namespace:

```monkey
let temp = 10;
let addOne = macro(value) { let temp = 1; value + temp; };
addOne(temp)  // 11
temp          // still 10
```

Free names in the template resolve at the definition site. Macro declarations
are currently top-level only, so this means the runtime session's top-level
environment, followed by builtins. A caller's local variable cannot replace a
template's helper function or builtin. Values are looked up at runtime, rather
than frozen when the macro is defined:

```monkey
let offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` still updates the same template scope, while functions and loops
have their usual child scopes. None of this adds a return or loop-control
boundary. Internally, identifiers carry syntax contexts; their displayed names
and source locations are unchanged.

#### Explicit identifier parameters

Use `name: ident` when a macro should deliberately refer to or declare a name
supplied by its caller. The argument must be an identifier, not an expression
or string. It is substituted in references **and binding positions** (`let`,
function parameters, and loop variables), keeping the supplied name's context:

```monkey
let remember = macro(name: ident, value) { let name = value; name + 1; };
remember(saved, 40)  // 41
saved                // 40; explicitly declared in the caller's scope

let increment = macro(target: ident) { target = target + 1; };
let calculate = fn(local) { increment(local); local; };
calculate(7)  // 8; explicitly updates the caller's local binding
```

The annotation describes the argument's syntax, not a runtime type. Other
parameters remain ordinary expression templates. Identifier arguments are
validated even if unused; unused expression arguments remain unexpanded and
unevaluated. `ident` is not a reserved word, and function parameter declarations
do not accept this annotation. Macro parameter names must be distinct.

Macros persist between REPL inputs and are not runtime function values.
Expression-parameter substitution respects bindings introduced by `let`,
function parameters, and loop variables. Expansion performs syntax substitution
only; there is no expansion-time evaluation of arithmetic, conditions, or
helper functions.

Binding analysis follows the syntax being expanded. A declaration within an
`if` branch shadows template parameters and macro names within that branch;
neither branch is executed to decide bindings after the conditional. Runtime
bindings from earlier REPL inputs are also outside this analysis. Use distinct
names for macros and runtime values, and avoid conditionally rebinding template
parameters or macro names.

Hygiene changes the previous implicit sharing behavior: replace a template's
exported `let saved = ...` with an identifier parameter, and pass caller-local
dependencies as arguments instead of relying on free names. Ordinary
`macro(...) { ... }` definitions and calls keep their syntax.

For code using the still older `quote` / `unquote` macro syntax, remove the
wrappers when migrating a template:

```monkey
// Before: obsolete syntax
let twice = macro(x) { quote(unquote(x) + unquote(x)); };

// After
let twice = macro(x) { x + x; };
```

`quote` and `unquote` no longer have special behavior. They are ordinary
identifiers and can be used as names for user-defined functions.

Incorrect argument counts, non-identifier arguments for `: ident` parameters,
and the 32-level nested expansion limit produce macro expansion errors.
Errors in the expanded body, such as division by zero,
are runtime errors. Both use the REPL diagnostic stream, and the REPL can
accept another submission afterward. Template nodes retain the definition's
source locations, substituted arguments retain their caller's source, and
runtime diagnostics include the macro call site. Expansion does not overwrite
the locations in a reusable definition.

For embedding, `evaluator.ExpandMacros` still returns `(ast.Node, error)`.
An `*evaluator.MacroExpansionError` exposes `Diagnostic()` with kind `macro`,
while its `Error()` method preserves the message-only form.

### Return

```monkey
let earlyReturn = fn(x) {
    if (x > 10) {
        return x;
    }
    x * 2
};
```

### Arrays

```monkey
let a = [1, 2, 3, "four", true];
a[0]    // Some(1)
a[-1]   // Some(true)
a[3]    // Some(four)
a[5]    // None
unwrap_or(a[0], 0) // 1
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // Some(value)
h[1]      // Some(one)
h[true]   // Some(yes)
h["missing"] // None
unwrap_or(h["key"], "") // "value"
```

Array subscripting, hash lookup, `first` and `last` always return an
Option, even when the value exists. Array indices accept the same
`[-len(a), len(a))` range as string indices and take O(1) time.
A negative integer hash key is just a key, not a position.
Non-Integer array indices and unhashable map keys are runtime diagnostics.
An explicitly stored None is a present payload: `[none()][0]` is Some(None),
while `[][0]` is None. For-in still iterates raw elements, not Options.

This is a breaking change from legacy direct-value lookups. Use
`is_some(a[i])` to test presence or `unwrap_or(a[i], fallback)` to obtain
a value. For nested indexing, handle each level explicitly, for example
`unwrap_or([[42]][0], [])[0]` returns Some(42). No automatic unwrapping
or truthiness-based presence check is added.

During the staged NULL migration, existing code or host-created containers
may still contain a legacy NULL. Looking up such a present payload reports
a diagnostic rather than manufacturing Some(NULL) or falsely returning None.
Use an explicit `none()` if absence is intentional. This transitional
boundary does not change array/hash construction, iteration or push.
`rest` returns a new array with the first element removed; empty and singleton
inputs both return an empty array.

### Built-in Functions

| Function | Description |
|----------|-------------|
| `type(value)` | Runtime type name as a string |
| `int(value)` / `float(value)` / `string(value)` | Explicit checked scalar conversions |
| `len(s)` | Length of string (Unicode-aware) or array |
| `split(s, sep)` | Split a string into an array of strings |
| `replace(s, old, new)` | Replace all non-overlapping matches |
| `trim(s)` | Trim surrounding Unicode whitespace |
| `upper(s)` / `lower(s)` | Simple Unicode case conversion |
| `some(value)` / `none()` | Construct an Option |
| `is_some(option)` | Test whether a value is present |
| `unwrap_or(option, fallback)` | Return the contained value or explicit fallback |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `print(...)` | Print values to the session's output stream |
| `args()` | Return the source file's command-line arguments as strings |
| `range(...)` | Lazy numeric range: `range(end)`, `range(start, end)`, or `range(start, end, step)` |

```monkey
let arr = [1, 2, 3];
len(arr)        // 3
first(arr)      // Some(1)
last(arr)       // Some(3)
first([])       // None
rest(arr)       // [2, 3]
rest([])        // []
push(arr, 4)    // [1, 2, 3, 4]

len("hello")    // 5
len("こんにちは")  // 5

print("Hello!", 42, true)
```

## Null compatibility and planned types

### Current interpreter behavior

There is no `null` literal or keyword; `null` remains an ordinary identifier.
The interpreter still returns a legacy internal null value for empty function
or block bodies, a false `if` without `else`, completed loops, and `print`.
Array/string indexing, missing hash keys, and empty `first` / `last` now
return explicit Options. `rest([])` and `rest([x])` return empty arrays.
Functions with no explicit `return` still return their last evaluated value.

This legacy value can be stored and passed to functions, but cannot be a hash
key. It compares equal to other internal null results, and unequal to every
other type. It and `false` are falsey; `0`, empty strings, and empty collections
are truthy. The REPL displays it as `null`. Runtime errors still propagate
immediately as diagnostics. These behaviors remain compatible during migration.

### Target design and staged migration

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
is non-null ordinary values: `Option<T>` represents absence, `Unit` represents
no meaningful result, and `Result<T, E>` represents a recoverable failure.
The runtime Option representation, string/array/hash lookup, and first/last
are implemented.
Unit, Result, static type checking and the remaining legacy NULL migrations
are **not implemented yet**.

| Current behavior | Target or decision for a follow-up task |
|------------------|-----------------------------------------|
| Empty bodies, `print`, completed loops | `Unit`; define its display and use in conditions |
| Empty `first` / `last`, missing hash keys | Option; present values are wrapped, missing values are None (#241) |
| Out-of-bounds indexing | String and array indexing return None; negative indices count from the end (#241) |
| `if` without `else` | Decide statement/`Unit` behavior versus value-returning expressions that require `else` or return `Option<T>` |
| `rest([])` | Returns an empty array (#241) |
| Runtime errors | Separate recoverable `Result` values from terminating diagnostics in [#210](https://github.com/smirror/monkey-go/issues/210) |

First, equality and the existing compatibility rules are fixed. Follow-up work
will introduce the runtime types and explicit handling one step at a time, with
migration examples and conformance tests for each changed API. A later static
checking stage must address types, exhaustive branching, and unhandled failures;
runtime `Option` / `Result` values alone do not prevent handling mistakes before
execution. The shared specification and conformance suite are tracked in
[#211](https://github.com/smirror/monkey-go/issues/211) and
[#212](https://github.com/smirror/monkey-go/issues/212).

## Source Locations

Tokens and parsed AST nodes retain a `token.Span` with a source name, the original
source text, and a half-open range `[Start, End)`. `Offset` is a zero-based UTF-8
byte offset; `Line` and `Column` are one-based, and columns count Unicode runes
(including a tab as one column). CRLF counts as one newline; lone CR and LF also
start a new line. EOF has a stable, zero-width span.

Use `lexer.NewWithFilename(filename, input)` to name a source; `lexer.New(input)`
remains available with an unnamed source. `Parser.Diagnostics()` returns syntax
errors with spans, while `Parser.Errors()` preserves the message-only API.
Unterminated strings and illegal characters are diagnosed instead of being
accepted or silently ending the input.

`ast.Node.Span()` covers the parsed expression or statement, including its
grouping/closing delimiters and a trailing semicolon when present. The node's
`Token.Span` still identifies its own literal, keyword, or operator. Sources are
immutable snapshots shared by nodes, so an earlier REPL definition keeps its
original text when later submissions are parsed. Manually constructed AST nodes
have an unknown (zero) span unless one is attached with `ast.SetSpan`.

## Diagnostics

Parser and runtime errors carry a kind, message, source span, and (for runtime
errors) the entered user-function call sites. `Parser.Errors()` and
`object.Error.Message`/`Inspect()` retain their message-only APIs. Use
`Parser.Diagnostics()` or `object.Error.Diagnostic()` for structured information,
and `diagnostic.Format` / `diagnostic.Write` to render it.

The command-line REPL writes diagnostics to stderr, and prompts/results to
stdout. `repl.Start(in, out)` retains combined output for compatibility;
`repl.StartWithErrorWriter(in, out, errOut)` separates diagnostics. The `print`
builtin uses the session's output writer in CLI, REPL and embedded execution.
Program input and a shared input-stream contract are tracked in #208.

Each complete REPL submission has a source name such as `<repl:1>`. A function
keeps the source that defined it, even when it is called by a later submission:

```text
>> let divide = fn(x) {
..   10 / x
.. };
fn(x){
(10 / x)
}
>> divide(0)
<repl:1>:2:6: runtime error: division by zero
  |   10 / x
  |      ^
  at divide (<repl:2>:1:1)
```

Frames run from the innermost call outward. Calls whose callee or arguments
failed before entry, calls with the wrong arity, and builtins do not add a user
function frame. The original error location is never replaced by an outer
statement's location. Syntax/runtime errors allow the REPL to continue;
input/output failures stop the session. Unfinished input at EOF is diagnosed by
the parser with its source location.

Locations use rune columns. ASCII source lines use a caret underline. Lines
containing non-ASCII text mark the offending range inline with `⟦` and `⟧`, for
example `"日本" ⟦+⟧ 1`. This works independently of terminal widths, including
emoji and combining sequences, and needs no external Unicode-width library.
An empty `⟦⟧` marks a zero-width position such as EOF. Tabs render as four spaces
and control characters are escaped. Multi-line ranges show their first line.
Hand-built ASTs without positions still produce message-only diagnostics.

The interpreter uses only the Go standard library. Tests additionally use rapid
for structured syntax generation and automatic shrinking of failing property
cases. Prefer the standard library and justify any future external module by a
concrete need.

## Feature
- [x] Unicode support
- [x] for-in loops
- [x] while loops
- [x] Syntax-template macros (`macro`, with ordinary call syntax)
- [x] logical operators

## Roadmap

### High Priority
- [x] Single-line comments (`//`)
- [x] Block comments (`/* */`)
- [x] Float type
- [x] Logical operators (`&&`, `||`)
- [x] Comparison operators (`<=`, `>=`)
- [x] Modulo operator (`%`)
- [x] `for-in` loops
- [x] `break` / `continue` within loops
- [x] `while` loops
- [x] Variable reassignment (`x = 10`)
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [ ] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`) with Option

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [ ] File I/O
- [ ] Explicit error handling (`Result`; migration tracked in #210)
- [ ] import / module system
- [ ] Standard input (`input()`)

# Reference

## main text

- [Writing An Interpreter In Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System For Monkey](https://interpreterbook.com/lost/)
- [Writing A Compiler In Go](https://compilerbook.com/)
- [monkey.org](https://monkeylang.org/)
- [official-code](https://interpreterbook.com/waiig_code_1.7.zip)

## subtext
- [kitasuke/monkey-go](https://github.com/kitasuke/monkey-go)
- [geovanisouza92/geo](https://github.com/geovanisouza92/geo)
- [skx/monkey](https://github.com/skx/monkey)
- [goby-lang/goby](https://github.com/goby-lang/goby)
- [prologic/monkey-lang](https://git.mills.io/prologic/monkey-lang)
- [newenclave/mico](https://github.com/newenclave/mico)
- [oldjun/pi](https://github.com/oldjun/pi)
- [ghost-language/ghost](https://github.com/ghost-language/ghost)
- [chrispine/crisp](https://github.com/chrispine/crisp)
- [langur](https://langurlang.org/)
- `*`[ludwigLanguage/ludwig](https://github.com/ludwigLanguage/ludwig)
- `*`[Flipez/rocket-lang](https://github.com/Flipez/rocket-lang)

`*` mean to be careful with license what uncertain or rigid.
