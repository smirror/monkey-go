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

## Repository layout

- `src/`: interpreter, frontend, runtime, static analysis, and all tests (including `src/conformance/` for execution-engine conformance, fixtures, and benchmarks).
- `docs/`: language specification and implementation documentation.
- `main.go`: thin CLI entry point retained for `go run main.go` and `go build .`.

Go unit tests remain next to the packages they test so that package-private
behavior and native fuzzing remain accessible. Go consumers of the previous
package paths should update imports from `monkey-go/<package>` to
`monkey-go/src/<package>` (including `monkey-go/src/conformance`).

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
Type 'exit' or press Ctrl+D (EOF) to quit.
>>
```

Type `exit` or press Ctrl+D on an empty terminal input line to quit (EOF; exit status 0). Multi-line `for`, `while`, `if`, and function bodies are supported;
the REPL uses a `.. ` continuation prompt until the delimiters close.

### Execute a source file

```sh
go build -o monkey .
./monkey repl
./monkey run program.mk hello "two words"
./monkey check program.mk
./monkey check --types program.mk
./monkey run --types program.mk
./monkey repl --types
```

```monkey
// program.mk
print(args()); // [hello, two words]
print(args()[0]); // hello
```

Running without a subcommand still starts the REPL. `run` executes the whole
file with a fresh session; it prints only explicit program output, not the
last expression. `args()` returns a new array of strings (excluding the file
name); the REPL has no program arguments. `check` parses and expands macros
without evaluating the program. Add `--types` to also resolve names and run
the static type checker, without changing the syntax-only default. Neither
mode detects every runtime-only error. See [static analysis and sessions](docs/type-analysis-session.md).

Exit status: 0 on success, 1 on runtime or IO failure, 2 on invalid command
usage, syntax errors or macro-expansion errors. Program output goes to stdout;
diagnostics go to stderr with the original filename and source coordinates.

### Modules

`import(path)` loads a source module in its own runtime and macro scope.
A module explicitly returns a HashMap with String keys as its public
namespace. All other bindings remain private, and exported functions retain
the module's own lexical environment.

```monkey
// math.mk
let offset = 1;
let add = fn(a, b) { a + b + offset };
{"add": add}
```

```monkey
// main.mk
let math = import("math.mk");
print(math["add"](20, 21)); // 42
```

```sh
./monkey run --module-root . main.mk
./monkey repl --module-root .
```

Module loading is disabled by default. The module-root grant is independent
of --fs-root and never grants read_file or write_file access. In file
execution, the selected main file must be inside the module root. In REPL,
imports initially resolve relative to the root. Inside a module, paths
resolve relative to its own logical source file, even inside exported
closures called later. Imports require a relative .mk path; ./ and ../
are normalized, but the resulting path must remain inside the root.
Absolute paths, backslashes, colons and NULs are rejected. The filesystem
adapter uses the same rooted UTF-8 regular-file access and 16 MiB source
limit as fileio. Grant only trusted dedicated module directories.

Imports are ordinary runtime calls, not keywords. The first successful
import initializes a module and caches its namespace by normalized logical
path within the session. Dependencies initialize when imported. Subsequent
imports return the identical namespace; lexical aliases such as ./lib.mk
share the cache. Symlink/hardlink aliases are not canonicalized to physical
file identity. Cycles (including importing the entry source) and depth
beyond 64 simultaneously initializing modules are diagnostics. Failed
initializations are not cached; prior side effects and successfully loaded
dependencies are not rolled back. Missing modules, invalid exports and
parse/runtime/macro failures are terminating module diagnostics rather than
ordinary file-I/O Results; the first imported-source diagnostic keeps its
source location and direct import call sites are traced. Export names must
be Strings and exports must be non-null ordinary values. An absent export
returns None using existing HashMap indexing. The namespace is a regular
HashMap; there are no implicit public declarations or dot access yet.
Module macros are private to their module. check does not execute imports
or recursively validate dependencies.

For embedded use, configure `engine.Options.Modules` with a host-owned
`ModuleSource` (a ReadText implementation), such as
`fileio.Access{Root: root, Read: true}`. Set `Entry` to the root-relative
logical entry filename, or leave it empty for root-relative session imports.
The filename passed to Execute is diagnostic metadata, not a capability.
Imports share the session's explicitly granted I/O and original arguments,
but do not share its runtime or macro bindings.

### Standard input

`input()` and `input("prompt")` read one line from the session's input.
The optional prompt is written without a newline to the same output as
`print`, before reading. The return value is a Result containing an Option:
`Ok(Some(line))` for a line, `Ok(None)` for EOF, or `Err(code)` for failure.

```monkey
let response = input("Name: ");
if (is_ok(response)) {
    let line = unwrap_or(response, none());
    if (is_some(line)) {
        print("Hello, " + unwrap_or(line, ""));
    }
} else {
    print(error_value(response));
}
```

LF and CRLF delimiters are removed; a final unterminated line is accepted
(and a final CR is removed by Go's ScanLines). Empty lines are Some(""),
not EOF. Invalid UTF-8 returns Err(invalid_utf8); unavailable input returns
Err(input_unavailable). Reader errors, oversized lines (scanner buffer limit
1 MiB including delimiter), and prompt write failures return Err(io_error).
A reader/scanner failure is terminal for that stream. Invalid argument type
or arity is a runtime diagnostic, not a Result. The existing print diagnostic
contract is unchanged.

CLI scripts receive standard input. REPL source collection and program
input consume the same buffered line stream sequentially: while a program
calls input, the next line is data, even if it spells exit. Only the REPL
source collector recognizes exit and multiline syntax. Embedded sessions
deny input unless the host sets `engine.Options.Stdin` to
`programio.NewLines(reader)` (import `monkey-go/src/programio`). The host
retains ownership of the reader; no process-global input is used.

### File access

File I/O is disabled by default, including in embedded sessions and the REPL.
Grant a directory explicitly for file execution:

```sh
./monkey run --fs-root ./data program.mk
./monkey run --fs-root ./data --fs-write program.mk
```

Flags precede the source filename. The source file is loaded by the host as
before; the root applies to program file I/O, not source loading. The first
command grants reading only; the second grants reading and writing.

```monkey
let data = read_file("input.txt"); // Ok(text) or Err(code)
if (is_ok(data)) {
    print(unwrap_or(data, ""));
} else {
    print(unwrap_or(error_value(data), "unknown"));
}
write_file("output.txt", "日本"); // Ok(6) with write grant
```

Both operations return Result values; access denial, missing files, invalid
paths or UTF-8, and filesystem failures are recoverable. Wrong argument
types or arity are runtime diagnostics. Read preserves newline bytes; write
creates or replaces a file (new file mode 0600 subject to umask), requires
existing parent directories and is not atomic. Success returns the number
of UTF-8 bytes written. Reads and writes are limited to 16 MiB per call.
Failure codes are `permission_denied`, `invalid_path`, `not_found`,
`invalid_utf8`, `too_large`, `not_regular_file`, and `io_error`.
Raw OS error strings and absolute host paths are not included in results.

Paths must be slash-separated relative paths within the granted directory;
absolute paths, dot/parent components, backslashes and NULs are rejected.
Go's `os.Root` enforces confinement during path resolution, including
symlink traversal. Only regular files are accepted after opening.
The root must be a trusted, dedicated directory: this is a filesystem
capability, not a process sandbox. It does not isolate mount points, hard
links, special-file opening (which may block), resource usage across calls
or trusted host code. Do not grant a directory with such unsafe entries to
untrusted scripts. Writes may be partially applied if I/O fails.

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

To grant file access, import `monkey-go/src/fileio`, open a directory with
`os.OpenRoot`, and set `engine.Options.Files` to
`fileio.Access{Root: root, Read: true, Write: false}`. Read and Write are
independent grants; the host owns and closes the root after use. With zero
options, file I/O is denied. Each session captures its own grants.

Import `monkey-go/src/engine`. The Go host receives the value and structured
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
go test ./src/evaluator -run='^TestMacroReuseProperty$' -count=1 -rapid.checks=1000
```

Native fuzzing explores malformed source, integer boundaries, and collection indexing. Each command
selects one target; adjust `-fuzztime` for a longer local run:

```sh
go test ./src/lexer -run='^$' -fuzz='^FuzzLexer$' -fuzztime=30s -parallel=2
go test ./src/parser -run='^$' -fuzz='^FuzzParser$' -fuzztime=30s -parallel=2
go test ./src/evaluator -run='^$' -fuzz='^FuzzIntegerArithmetic$' -fuzztime=30s -parallel=2
go test ./src/builtin -run='^$' -fuzz='^FuzzStringIndexDirections$' -fuzztime=30s -parallel=2
go test ./src/builtin -run='^$' -fuzz='^FuzzArrayIndex$' -fuzztime=30s -parallel=2
```

The lexer/parser targets accept up to 4 KiB per input and check progress, source
spans, and diagnostics without evaluating arbitrary programs. Integer operations
are compared with `math/big`, including checked overflow and zero-divisor errors.
Indexing fuzz tests compare forward/reverse UTF-8 units and array indices against independent enumeration.
CI runs each fuzz target for 15 seconds alongside the regular race/coverage suite.
Failures save minimized cases under the package's `testdata/fuzz` or
`testdata/rapid` directory; CI uploads them as artifacts. Keep those cases with
the corresponding fix so ordinary `go test` runs replay the regression.

## Language specification and conformance

The [normative baseline](docs/language-spec.md) defines the behavior shared
by the reference interpreter and future execution engines. Examples in this
README are informative. Changes to language semantics must update the
specification and corresponding [conformance fixtures](src/conformance/cases.json)
in the same pull request.

```sh
go test ./src/conformance -v
go test ./src/conformance -run '^$' -bench BenchmarkInterpreter -benchmem
```

The suite uses the engine session contract, not the interpreter AST. It checks
typed returned values, exact stdout, and structured diagnostics across single
and multiple submissions. A future VM provides a session factory and runs the
same cases unchanged. Benchmarks measure parse, expansion and evaluation
together; they do not isolate VM dispatch or JIT performance.

## Syntax

### Variables

```monkey
let x = 5;
let name = "Monkey";
let flag = true;
let mut count = 0;
count += 1;
```

Bindings are immutable by default. Use `let mut` when reassignment is
necessary; both forms are runtime declarations, not compile-time constants.
Redeclaring a name creates a new binding, rather than modifying the old one.

```monkey
let x = 1;
let read = fn() { x };
let x = 2;
read() // 1
x      // 2

let mut n = 0;
let next = fn() { n += 1 };
next(); next();
n // 2
```

Closures capture visible binding cells, not a dynamic lookup of later
declarations. Directly declared function literals can call themselves.
General forward references are not supported yet. `mut` is contextual:
`let mut = 1` is also valid and declares an immutable binding named mut.
Static type checking remains a separate step; immutability is not a
compile-time constant or a deep-freeze operation.

### Type annotation syntax (parsing and static analysis)

```monkey
let value: i64 = 42;
let mut items: Array[Option[i64]] = [];
let add = fn(a: i64, b: i64) -> i64 { a + b };
let callback: fn(lazy i64) -> String = fn(lazy x) { string(x) };
let item: i64 | None = none();
```

The parser and AST support these annotations, including Python-style square-bracket type arguments,
unions and callable types. The binding keywords and Rust-style fixed-width
numeric names remain unchanged. Identifiers can now contain digits after their
first character. The type model uses Rust-style numeric names such as
`i64` and `f64`. The unchecked interpreter rejects annotated declarations or functions.
Opt-in typed run and REPL check types before lowering annotations and
executing code. `check --types` invokes the independent
static checker; ordinary `check` still performs syntax and macro checks only.
See [typed execution](docs/typed-execution.md) for state and migration rules.

### Fixed-length tuples

```monkey
let item: Tuple[i64, String] = (42, "text");
item[0]; // i64
item[-1]; // String
get(item, 1); // Option[String]
let (number, label) = item;
(42,); // singleton
```

Tuples have a type per position, unlike arrays. Empty parentheses are Unit
and a parenthesized expression without a comma is grouping. See
[tuple types](docs/tuple-types.md) for static index and equality rules.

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
`RANGE`, `OPTION`, `RESULT`, or `UNIT`). It does not create type objects or perform
static type checking.

| Input | `int(value)` | `float(value)` | `string(value)` |
|---|---|---|---|
| Integer | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| Float | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Unit or other unsupported types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
described above, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime diagnostics, not Unit or None results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and Unit are not silently stringified.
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
let mut x = 10;
x += 2;  // 12
x *= 3;  // 36
x /= 4;  // 9
x -= 1;  // 8
```

`+=`, `-=`, `*=`, and `/=` require an existing mutable identifier, use the
corresponding binary operator's type and error rules, and return the assigned
value. Like `=`, they associate right to left: `x += y *= 2` updates
`y` before storing the result in `x`.

The target binding and old value are captured before the right-hand side is
evaluated once. Even if that expression shadows the name or assigns to the
same variable, the final store targets the original slot. A lazy mut parameter
is forced once and updated locally, not in the caller. A missing or immutable
binding fails before evaluating the right-hand side. Errors and control-flow exits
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
"こんにちは"[1]   // "ん"
"日🙂本"[1]       // "🙂"
"日🙂本"[3]       // None
"abc"[-1]         // "c"
"abc"[-3]         // "a"
"abc"[-4]         // None
```

String subscripts accept zero-based Integer indices and return a
one-code-point String directly, not a byte or a separate character type.
Negative indices count from the end: -1 is the last decoding unit, and
`-len(s)` is the first when the string is not empty.
They count the same UTF-8 decoding units as `len` and `split(s, "")`:
combining marks, regional indicators, and ZWJ sequences are not grouped into
grapheme clusters. There is no normalization; malformed UTF-8 bytes count
individually and are preserved by indexing. Indexing scans directly from the
appropriate end in O(n) worst-case time and O(1) auxiliary space; -1 does
not require counting the entire string or building a rune array.
A valid position returns the character directly; an index outside
`[-len(s), len(s))` (including any index into an empty string) returns `None`.
A non-Integer index remains a type diagnostic, not an absent value.
This API does not introduce implicit NULLs or exceptions for absence.
Array and hash map subscripts follow the same direct-value-or-None contract.
Use `get(s, i)` for an always-Option lookup. Array indices also accept
negative positions; hash maps treat negative integers as keys.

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
let ch = get("日本", 1);   // Some(本)
is_some(ch)                // true
unwrap_or(ch, "?")         // "本"
unwrap_or(get("日本", 2), "?")   // "?"
"日本"[2] == none()         // true
some(false) == none()       // false
type(ch)                   // "OPTION"
```

`some(value)` and `none()` construct present and absent Options.
`is_some(option)` tests the presence tag, and `unwrap_or(option, fallback)`
explicitly returns the payload or fallback. Like other builtins, arguments
are eager; the fallback is evaluated even when the value is present.
There is no implicit extraction or panicking unwrap operation.
`some(())` is a present Unit payload; `some(none())` remains a distinct
present nested Option. Legacy host Null/nil payloads are rejected. Both Some and None are truthy under the existing
truthiness rules; test presence with `is_some`, not `if (option)`.
Option values cannot be hash keys. `type` reports `OPTION`. Static analysis
checks `Option[T]` and tagged match exhaustiveness.

### Result values

```monkey
let result = ok(42);
is_ok(result)               // true
unwrap_or(result, 0)        // 42
let failure = err("not_found");
is_ok(failure)              // false
error_value(failure)        // Some(not_found)
unwrap_or(failure, 0)       // 0
type(failure)               // "RESULT"
```

`ok(value)` and `err(value)` construct Result values, including Unit
payloads such as `ok(())`. They reject legacy host Null/nil and do not turn
an evaluator diagnostic into a value.
`is_ok` tests the success tag; `error_value` returns Some(error) for Err
and None for Ok. `unwrap_or` accepts either Option or Result; its fallback
is eager. Results compare by tag and ordinary payload equality, including
nested Results, and are not hashable. Both tags retain ordinary truthiness;
check success explicitly with `is_ok`. Result values are not automatically
propagated as evaluator errors. Existing diagnostics still propagate.

Use `and_then(result, fn(value) { ... })` to chain operations that return
Result. On Err, the original failure passes through unchanged.
`or_else(result, fn(error) { ... })` runs a recovery callback only on Err;
on Ok it passes the original success through unchanged.

```monkey
let r = and_then(ok(21), fn(x) { ok(x * 2) }); // Ok(42)
and_then(err("missing"), fn(x) { ok(x + 1) }); // Err(missing)
or_else(err("missing"), fn(e) { ok(0) });      // Ok(0)
```

Callbacks receive the already evaluated payload and must return Result
when invoked. The function expression and other arguments are evaluated
eagerly, but the inactive callback body is never executed. Callable type
and known user-function arity are validated even on the inactive branch.
Callback diagnostics are not caught or converted to Err; they retain
their original diagnostic information. No implicit unwrapping, Go panic
capture, try/catch, or automatic function-return propagation is provided.
Explicit Result chains distinguish recoverable failures from terminating
diagnostics (#210). Static analysis checks the payload types and exhaustiveness
of tagged match expressions.

### Tagged pattern matching

```monkey
match get([1, 2], 0) {
    Some(value) => value + 1,
    None => 0,
};
```

The subject is evaluated once. Nested Some/None and Ok/Err patterns, a
wildcard and immutable arm-local binders are supported. `match` is reserved.
See [pattern matching](docs/pattern-matching.md).

### Equality

`==` and `!=` return Booleans. Operands are evaluated once, left to right;
an operand error propagates immediately. `!=` is the negation of `==`.

| Operands | Rule for `==` |
|----------|---------------|
| Two numbers (Integer or Float, including mixed types) | Compare their exact represented numeric values |
| Two booleans | Compare their values |
| Two strings | Compare their exact contents, without Unicode normalization or case folding |
| Different types other than mixed numeric operands | `false`, without implicit conversion |
| Two arrays | Equal elements in the same order |
| Two hashes | Equal key sets and recursively equal associated values |
| Two functions, builtins, or ranges | `true` only for the same object; closure state is not compared |
| Two Options | Compare the presence tag and, if both are present, their payloads using ordinary equality |
| Two Results | Compare the success tag and payloads using ordinary equality |
| Two Units | Equal (Unit has exactly one value) |

```monkey
"日" + "本" == "日本"  // true
1 == "1"             // false
[1] == [1]           // true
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

With an `else` branch, `if` returns the last evaluated value of the selected
branch. Without `else`, it executes the selected body for its effects and
always produces Unit (`()`) on normal completion, regardless of the
condition. A `return`, `break`, `continue`, or diagnostic still propagates.

```monkey
if (true) { 42 }             // ()
if (false) { 42 }            // ()
if (true) { 42 } else { 0 } // 42
```

This changes the old one-sided if behavior: write an explicit else when
you need the branch value.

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

Each iteration has a fresh loop-local scope and binding. The loop variable is
immutable by default; use `for mut i in values { ... }` to update it locally.
An outer variable with the same name is not overwritten. Assignments to
mutable outer bindings still work. A loop produces Unit (`()`); `return` and
errors propagate immediately. C-style three-clause `for` and `++` are not
supported.

### While Loops

Use `while condition { ... }` to repeat a body while its condition is true.
The condition is an ordinary expression; parentheses such as `while (n < 3)`
are also accepted. The body must be enclosed in `{}`.

```monkey
let mut n = 0;
let mut total = 0;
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
the same truthiness as `if`: `false` and Unit (`()`) are falsey;
other values, including `0`, empty strings, and empty arrays, are true.

Each condition is evaluated in the surrounding scope. The body uses a separate
fresh loop-local child scope for each iteration, just as in `for`. A `let`
inside the body stays in that iteration's scope. Assignment to an existing
mutable outer variable updates it, so `n = n + 1` in the example changes the
next condition. A body-local `let n = ...` would shadow the outer `n` instead.

`while` and `for` can nest in either order. A completed `while` has the same
result as `for`; body expression values are discarded, and `return` or errors
propagate immediately from either the condition or the body.

### Loop Control

`break` exits the innermost loop, while `continue` skips the rest of its body
and starts the next iteration. They work in nested `if` blocks as well:

```monkey
let mut total = 0;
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

`break` and `continue` may take an optional loop label, but no value. The trailing semicolon may be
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

#### Labeled loops

Use a label before `for` or `while` to target an enclosing loop directly.

```monkey
let mut visits = 0;
outer: for i in range(3) {
    for j in range(5) {
        if (j == 2) { break outer; }
        visits += 1;
    }
}
visits // 2
```

`break outer` exits the named loop; `continue outer` starts its next
iteration. A bare control statement still targets the innermost loop.
Labels are separate from variable names and must name an enclosing
loop in the same function. The label must be on the same line as the
control keyword. Reuse of a label in sequential loops is allowed, but
nested active labels with the same name in source are rejected.
A loop's own iterable/condition is outside its control scope.
Macro-introduced labels are hygienic; labels themselves are not
substituted by macro parameters. Control cannot escape a lazy argument
or a function. Arbitrary goto and numeric break depths are not supported.

### Functions

```monkey
let add = fn(x, y) {
    x + y
};

add(3, 4)  // 7
```

Functions are first-class values. The last evaluated expression is the return value.
Function calls require exactly the declared number of arguments; otherwise
they return a Monkey runtime error. An empty function body returns Unit (`()`).
A bare `return;` (or `return` immediately before a closing brace or EOF)
returns Unit; `return ();` is equivalent. A newline alone does not end a
return statement with a following expression.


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

let mut n = 0;
let twice = fn(lazy x) { x + x };
twice(n = n + 1)  // 3; n is now 2

let unless = fn(condition, lazy body) {
    if (!condition) { body; }
};
unless(true, 1 / 0)  // (); no division occurs

let repeat = fn(count, lazy body) {
    for i in range(count) { body; }
};
repeat(3, n = n + 1)  // n is now 5
```

The deferred expression captures the caller's visible bindings, not the
callee's local scope, and observes changes to captured mutable cells. New
local declarations during forcing stay in the deferred environment. Escaping
closures may retain these bindings. Forwarding a lazy argument to another
lazy parameter does not force it. Parameters are immutable by default; use
`fn(mut x)` for a mutable eager parameter or `fn(lazy mut x)` for a mutable
by-name parameter. Assigning to a lazy mut parameter replaces its local
binding; it does not assign back to the caller's expression.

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

let mut counter = 0;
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
let mut offset = 3;
let addOffset = macro(value) { value + offset; };
let calculate = fn(offset) { addOffset(2); };
calculate(40)  // 5; uses the top-level offset, not the function parameter
offset = 8;
calculate(40)  // 10
```

Each execution has its own storage for introduced bindings. Returned closures
retain that storage; later executions do not overwrite it. `let` inside an
executed `if` declares a fresh cell in the same template scope, while functions and loops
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
let calculate = fn(mut local) { increment(local); local; };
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
a[0]    // 1
a[-1]   // true
a[3]    // "four"
a[5]    // None
a[0] + 2 // 3
get(a, 0) // Some(1)
```

### Hashes

```monkey
let h = {"key": "value", 1: "one", true: "yes"};
h["key"]  // "value"
h[1]      // "one"
h[true]   // "yes"
h["missing"] // None
unwrap_or(get(h, "key"), "") // "value"
```

Array, string and hash subscripting return the found value directly, or
None on absence. Array indices accept the same `[-len(a), len(a))` range
as string indices and take O(1) time. A negative integer hash key is just
a key, not a position. Non-Integer array indices and unhashable map keys
are runtime diagnostics. Nested indexing can be written as `[[42]][0][0]`.
For-in still iterates raw elements.

Use `get(collection, index)` for an explicit Option: Some(value) on success,
None on absence. `first` and `last` also return explicit Options.
Direct subscripting cannot distinguish a stored None from an absent entry:
both evaluate to None. `get([none()], 0)` is Some(None), whereas
`get([], 0)` is None. A stored Some is returned as-is; there is no general
implicit unwrapping. Use `is_some(get(a, i))` for presence checks or
`unwrap_or(get(a, i), fallback)` to supply a fallback.

Direct subscripting has a value-or-None runtime contract, not a uniform
`Option[T]` signature. Missing values do not stop evaluation by themselves,
but using None in an operation requiring another type is a type diagnostic.
Static checking of this union-like result remains a future design task.

Unit is an ordinary payload: [()][0] is (), while get([()], 0) is Some(())
and get([], 0) is None. Monkey source no longer creates legacy Null.
Host-created containers containing an old Null or Go nil still produce
a diagnostic on lookup; this compatibility boundary does not change
array/hash construction, iteration or push.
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
| `unwrap_or(option_or_result, fallback)` | Return a present/successful value or explicit fallback |
| `ok(value)` / `err(value)` | Construct a Result |
| `is_ok(result)` | Test the success tag |
| `error_value(result)` | Option containing the failure payload |
| `and_then(result, fn)` | Chain a Result-returning success callback |
| `or_else(result, fn)` | Recover from an Err using a Result-returning callback |
| `import(path)` | Load a cached module export HashMap with a module-source grant |
| `read_file(path)` | Result containing UTF-8 file text |
| `write_file(path, text)` | Result containing UTF-8 bytes written |
| `get(collection, index)` | Explicit Option for array, string or hash lookup |
| `first(arr)` | Some(first element) or None |
| `last(arr)` | Some(last element) or None |
| `rest(arr)` | New array without the first element (empty if input is empty) |
| `push(arr, val)` | New array with val appended |
| `map(arr, fn)` | Transform each element |
| `filter(arr, fn)` | Keep elements for which the predicate returns true |
| `sort(arr)` / `sort(arr, less)` | Stable, non-mutating sort |
| `reverse(arr)` | New array in reverse order |
| `keys(hash)` / `values(hash)` | Corresponding arrays in canonical key order |
| `input()` / `input(prompt)` | Result containing an optional line of input |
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

### Collection functions

```monkey
let a = [3, 1, 2];
map(a, fn(x) { x * 2 })          // [6, 2, 4]
filter(a, fn(x) { x > 1 })       // [3, 2]
sort(a)                          // [1, 2, 3]
sort(a, fn(x, y) { x > y })      // [3, 2, 1]
reverse(a)                       // [2, 1, 3]
a                                // [3, 1, 2]
keys({"b": 2, "a": 1})           // [a, b]
values({"b": 2, "a": 1})         // [1, 2]
```

All six functions return fresh arrays, including empty results. They do not
mutate the input container or deep-copy its elements. Map and filter call
their callback once per element, in input order. Callbacks receive evaluated
element values, even if their parameters are by-name. A callback may be a
user function or builtin. User-function arity is checked even for empty input;
builtin arity is checked when called. Filter requires a Boolean predicate.
Map accepts Unit and explicit Options (including None) as ordinary values;
legacy host Null/nil results are rejected.
Callback errors propagate immediately with the original diagnostic; prior
side effects are not rolled back and no partial result is returned.

Sort is stable and accepts either all numbers (Integer and finite Float
may mix, using exact numeric comparison) or all Strings (lexicographic UTF-8
byte order, without normalization). Other element types or number/string
mixtures require a comparator. `sort(arr, fn(a, b) { ... })` takes a two-argument
Boolean predicate returning true when a must precede b. It must define a
strict weak order; consistency is the caller's responsibility. Equal elements
retain input order. Sorting takes O(n log n) comparisons and O(n) auxiliary
storage and stops immediately on a callback diagnostic.

Keys and values use the same deterministic order: Boolean (false then true),
Integer (signed ascending), String (lexicographic). This is canonical order,
not insertion order; it does not change hash literal evaluation or the
existing hash display. The same unmodified hash produces corresponding key
and value arrays. These functions share the engine-independent builtin
implementation, with callable resolution supplied by the execution engine.

## Unit, absence and planned types

Unit has exactly one value, written `()`, and runtime type name `UNIT`.
It represents normal completion without a meaningful result. It is a
regular value, equal to every other Unit, distinct from None, false,
zero, and the empty string, and is not a hash key. It can be stored in
collections and passed as a function argument, including `some(())`,
`ok(())` and `err(())`.

```monkey
type(())                    // "UNIT"
fn() {}()                   // ()
fn() { return; 42 }()       // ()
if (true) { print("ok") }   // prints ok, returns ()
get([()], 0)                // Some(())
get([], 0)                  // None
```

Empty bodies, bare return, loops, print and if without else now yield
Unit. A function with no explicit return still returns its last evaluated
value; trailing semicolons do not discard that value. The REPL displays
Unit as `()`. A completely empty or comment-only submission has no result
(Go nil), which is distinct from a submission evaluating to Unit.
Unit and false are falsey under the current dynamic condition rules;
static Boolean-only conditions will be considered during type checking.
No `null` literal or keyword exists. The Go host's deprecated Null object
and evaluator.NULL remain solely for backwards compatibility, not normal
Monkey evaluation. Explicitly host-injected Null values are outside the
non-null language guarantee.

The adopted direction in [#197](https://github.com/smirror/monkey-go/issues/197)
separates the roles of Unit, Option, Result and terminating diagnostics.
The runtime representations and explicit handling APIs are implemented.
Generic type arguments and static checking are available for analysis;
opt-in typed execution and tagged-pattern exhaustiveness checking are available; automatic propagation syntax remains future work. The shared specification and conformance
suite are tracked in [#211](https://github.com/smirror/monkey-go/issues/211)
and [#212](https://github.com/smirror/monkey-go/issues/212).

Compatibility changes (#250): code comparing the old internal null
result should compare against `()`; code expecting the value of a
successful if without else should supply an else branch. Unit is not
the None tag, and Option/Result payloads no longer need to reject
successful procedures.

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
Program input uses the session's shared line reader; source collection and program reads are separate operations (#208).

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
- [x] Immutable and mutable bindings (`let` / `let mut`) with lexical capture
- [x] `type()` function

### Medium Priority
- [x] Escape sequences (`\n`, `\t`, `\\`)
- [x] Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- [x] String functions (split, replace, trim, upper/lower)
- [x] Array/Hash functions (map, filter, sort, reverse, keys, values)
- [x] Type conversion functions (`int()`, `string()`, `float()`)
- [x] String indexing (`str[0]`); None for absence, explicit Option via `get`

### Language design (future)
- [ ] Methods on structs without class inheritance (Go/Rust)
- [ ] Structural interfaces and explicit traits (`impl`-style)
- [ ] Function decorators as composition, not AST rewrites

### Low Priority
- [ ] switch / case
- [x] File I/O (explicit rooted host grants and Result)
- [x] Explicit Result handling (`and_then`, `or_else`; #210)
- [x] import / module system (explicit namespace and module-root grant)
- [x] Standard input (`input()`, explicit Result and Option)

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

## Documentation site (optional)

The existing `docs/` Markdown files also power a [Blume](https://useblume.dev/)
documentation site. The Go build and tests do not require Node.js.
Use Node.js 22.19 or later:

```sh
npm install
npm run docs:dev
npm run docs:build
npm run docs:validate
npm run docs:preview
```

The static site is emitted to `dist/`, with local search and agent-readable
Markdown and `llms.txt`. No deployment is configured.

Run `npm run docs:eval` separately with an authenticated Codex CLI (or
`npm run docs:eval -- --agent claude`). This uses model calls to check
documentation answerability, not interpreter conformance. The Go conformance
suite remains authoritative for implementation behavior.
