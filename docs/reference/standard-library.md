# Standard library

Use built-in functions for global operations and receiver methods for data operations.
See [receiver methods](intrinsic-methods.md) for the available methods and
[language specification](language-spec.md) for evaluation and collection rules.

## Embedded Monkey modules

The checked interpreter and VM include the standard modules listed below.
Use `--types` or `--engine=vm`. Importing one requires no module root or data-file grant. File operations still
require the corresponding [file grant](#file-access).

```monkey
let seq = import("std:seq")
let pairs = seq.zip(["a", "b", "c"], [10, 20])
let total = seq.fold(pairs, 0, fn(acc, pair) { acc + pair[1] });
(pairs.take(1).collect(), total) // ([(a, 10)], 30)
```

```monkey
let opt = import("std:option")
fn positive(n: i64) -> Option<i64> {
    if n > 0 { some(n) } else { none() }
}
let a = opt.andThen([42].first(), positive)
let b = opt.andThen([-1].first(), positive);
(a, b) // (Some(42), None)
```

| Module and function | Result and evaluation |
| --- | --- |
| `std:seq` · `fold<T, U>(items: Iterator<T>, initial: U, combine: fn(U, T) -> U) -> U` | Traverse once from left to right. Return the initial value for an empty source. Call the function once per element. |
| `std:seq` · `zip<A, B>(left: Array<A>, right: Array<B>) -> Iterator<Tuple<A, B>>` | Capture both array values. Produce pairs on demand in index order, ending at the shorter length. Repeatable like any [Iterator](iterator.md). |
| `std:option` · `andThen<T, U>(value: Option<T>, next: fn(T) -> Option<U>) -> Option<U>` | Return None for None. Otherwise call the function exactly once and return its Option. |

Arguments evaluate eagerly, once in source order. A callback failure stops
the operation and retains the call stack. A fold takes one step per input
and retains one accumulator. Limit infinite sources with `take`. The array helper `seq.zip`
uses [Iterator.zip](iterator.md#combining-iterators). Each step reads at
most two array positions without building an intermediate array. Option composition adds a single tag check. These bounds exclude work
and allocations inside callbacks and the source iterator.

The embedded modules in `src/engine/stdlib` implement sequence, search,
Option, Result, test, byte-order and time arithmetic operations in Monkey. They call private
Go primitives for calendar conversion, numeric functions, UTF-8, checksums,
data formats, regular expressions and
[binary files](#binary-files). The public API consists of the names each module explicitly marks with
`export`; the legacy final literal export map remains supported for modules
that use that form. A module must choose one form and cannot mix them.
Importing a module adds no global function or receiver method. The sources
are compiled into the
same release as the executable or Go host. Changing them requires a rebuild.

The names `std:seq`, `std:search`, `std:option`, `std:result`, `std:math`,
`std:bytes`, `std:csv`, `std:json`, `std:regex`, `std:time`, `std:test`, `std:host` and `std:fs` are exact and independent
of the importer's location. An unknown `std:`
name fails during checking and is
never sent to a host loader. Ordinary paths such as `seq.mk` still require
a separate source grant. Type checking loads only referenced modules.
Each session caches the checked source and initializes a module on first
execution. See [typed modules](typed-modules.md) for cache and export rules.

### Searching iterators

Pass `std:search` an `Iterator<T>` and a predicate of type `fn(T) -> Bool`.
For an array, range or string, call `.iter()`. Each operation starts a new
traversal and tests items in order.

| Operation | When it stops | If it reaches the end |
| --- | --- | --- |
| `find(items, test) -> Option<T>` | `Some(item)` at the first match | `None` |
| `any(items, test) -> Bool` | `true` at the first match | `false` |
| `all(items, test) -> Bool` | `false` at the first mismatch | `true` |

```monkey
let search = import("std:search")
let items = [12, 0, 9].iter()
let first = search.find(items, fn(n) { n < 10 })
let anyMissing = search.any(items, fn(n) { n == 0 })
let allAvailable = search.all(items, fn(n) { n > 0 });
(first, anyMissing, allAvailable) // (Some(0), true, false)
```

The tests run at most once per visited item. No subsequent item is
requested after the answer or a diagnostic. A found `None` is
`Some(None)`. Search uses constant extra space beyond the source cursor
and callbacks. An infinite source can run forever if no item decides the
answer. Use [take](iterator.md) to bound the search.

### Option and Result transformations

`std:option.map` transforms a present value and wraps the result in
`Some`. Use `andThen` when the callback already returns the desired Option.
`orElse` accepts a zero-argument function so an expensive fallback can be
computed only on absence.

```monkey
let opt = import("std:option")
let names = {"default": "anonymous"}
let user = opt.orElse(names.get("user"), fn() { names.get("default") })
opt.map(user, fn(s) { s.upper() }) // Some(ANONYMOUS)
```

`std:result` transforms either the success or the error payload. The other
branch passes through unchanged. Use the existing Result methods
`andThen` and `orElse` for callbacks that themselves return a Result.

```monkey
let result = import("std:result")
let units = result.map(i64.parse("21"), fn(n) { n * 2 })
let bad = result.mapErr(i64.parse("x"), fn(e) { "line 2: " + e });
(units, bad) // (Ok(42), Err(line 2: invalid_syntax))
```

| Module | Signature | Callback runs once on |
| --- | --- | --- |
| `std:option` | `map<T, U>(Option<T>, fn(T) -> U) -> Option<U>` | Some |
| `std:option` | `orElse<T>(Option<T>, fn() -> Option<T>) -> Option<T>` | None |
| `std:result` | `map<T, U, E>(Result<T, E>, fn(T) -> U) -> Result<U, E>` | Ok |
| `std:result` | `mapErr<T, E, F>(Result<T, E>, fn(E) -> F) -> Result<T, F>` | Err |

Each operation checks one tag. Arguments, including the callback expression,
are evaluated once from left to right. Only the selected callback body runs.
A diagnostic inside it stops evaluation. Supply the full input type when
one branch cannot be inferred, e.g. `let x: Result<i64, String> = ok(21)`.

### Assertions

Use `import("std:test")` in ordinary checked code or with
[`monkey test`](source-tools.md#running-tests).
`assert(condition: Bool, message: String)` and
`equal<T>(actual: T, expected: T)` both return `Result<Unit, String>`.
Success is `Ok(())`. Failure is `Err(message)` for an assertion or
`Err("values differ")` for unequal values. Equality uses Monkey's `==`
on two values of the same type. Each argument is evaluated once.

### Math

Import `std:math` for `sqrt`, `log` (natural logarithm), `sin`, `cos`,
`tan` (radians) and `pow(base, exponent)`. These functions take `f64`
arguments and return `Result<f64, String>`.

```monkey
let math = import("std:math")
let roots = [0.0, 4.0, 9.0].map(math.sqrt);
(roots, math.sqrt(-1.0)) // ([Ok(0.0), Ok(2.0), Ok(3.0)], Err(domain))
```

The functions use Go's binary64 math operations. A typed integer or
`f32` needs an explicit `f64(x)`. Widening a finite `f32` preserves its
stored value. Converting a large integer can round it, including
`9007199254740993` to `9007199254740992`. An explicit `f32` conversion of
a successful result rounds again to binary32 and rejects non-finite results.
Do not rely on identical last bits for transcendental functions across hosts.

Negative square roots, nonpositive logarithms, zero raised to a negative
power and negative bases with non-integral exponents give `Err(domain)`.
`pow(0.0, 0.0)` returns `Ok(1.0)`. Overflow gives `Err(overflow)`, and
underflow can produce a subnormal or zero. A non-finite host argument
gives `Err(non_finite)`. Errors in the argument expression itself, such as
division by zero, occur before the call.

### Bytes and checksums

`std:bytes` uses ordinary `Array<u8>` arrays. Conversions preserve byte order
and produce independent values. `encodeUTF8(String)` and
`decodeUTF8(Array<u8>)` return a Result with a byte array and a String,
respectively. They preserve NUL bytes and Unicode spelling. Malformed
text gives `Err(invalid_utf8)` without substituting replacement characters.
`sha256(Array<u8>)` returns a Result containing 64 lowercase hex digits computed
with Go's `crypto/sha256`. Each of these three functions accepts at most
1 MiB of input and returns `Err(too_large)` above it. Error payloads are
strings.

```monkey
let bytes = import("std:bytes")
fn checksum(text: String) -> Result<String, String> {
    bytes.sha256(bytes.encodeUTF8(text)?)
}
checksum("abc") // Ok(ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad)
```

`u32LE` and `u32BE` encode one `u32` into four bytes, least or most
significant byte first. `readU32LE` and `readU32BE` accept exactly four
bytes and return `Option<u32>`. A shorter or longer array gives `None`.

```monkey
let bytes = import("std:bytes")
let data = bytes.u32BE(305419896);
(data, bytes.readU32BE(data), bytes.readU32LE([1])) // ([18, 52, 86, 120], Some(305419896), None)
```

### CSV

`std:csv` reads and writes comma-separated Unicode text. `decode(String)`
returns `Result<Array<Array<String>>, String>` and `encode(Array<Array<String>>)` returns
`Result<String, String>`. A header is an ordinary row. The codec preserves
spaces and leading zeros, with no type inference.

```monkey
let csv = import("std:csv")
let rows = [["id", "name"], ["01", "Lima, Perú"]]
fn roundTrip(table: Array<Array<String>>) -> Result<Array<Array<String>>, String> {
    csv.decode(csv.encode(table)?)
}
roundTrip(rows) // Ok([[id, name], [01, Lima, Perú]])
```

- Double quotes surround fields containing commas, quotes or newlines.
  A pair of quotes represents one quote inside a quoted field. The writer
  terminates each record with LF and quotes a single empty field as `""`.
  The reader ignores blank lines and normalizes CRLF to LF even inside
  quoted fields, following Go's `encoding/csv`.
- An empty table encodes as an empty string. Rows must have the same
  positive field count. Invalid widths give `Err(row_width)`, malformed
  quoting gives `Err(invalid_csv)`, and malformed UTF-8 gives
  `Err(invalid_utf8)`.
- The text and encoded output are each limited to 1 MiB. A table can have
  at most 65,536 fields in total. Exceeding a limit gives `Err(too_large)`.
  These functions perform no file operations.

### JSON

`std:json` exports a recursive enum `Value` and two functions.
`decode(String)` returns `Result<Value, String>`. `encode(Value)` returns
`Result<String, String>`. Import the module with an immutable binding
to name its variants, including in [patterns](pattern-matching.md).

| Variant | JSON representation |
| --- | --- |
| `Null` | The literal `null`. An absent key, Monkey `None` and Unit remain distinct. |
| `Boolean(Bool)` | `true` or `false` |
| `Number(String)` | One JSON number token, preserving digits, exponent spelling and negative zero |
| `Text(String)` | A Unicode string |
| `List(Array<Value>)` | An ordered array of JSON values |
| `Object(Array<Tuple<String, Value>>)` | Members in input order, with unique names |

```monkey
let json = import("std:json")
fn readId(text: String) -> Result<String, String> {
    let doc = json.decode(text)?
    if let json.Value.Object(fields) = doc {
        for (key, value) in fields {
            if key == "id" {
                if let json.Value.Number(digits) = value { return ok(digits) }
            }
        }
    }
    err("missing_id")
}
readId("{\"id\":9007199254740993,\"note\":null}") // Ok(9007199254740993)
```

```monkey
let json = import("std:json")
let value = json.Value.Object([
    ("n", json.Value.Number("-0.00E+2")),
    ("note", json.Value.Null)
]);
json.encode(value) // Ok({"n":-0.00E+2,"note":null})
```

The decoder accepts one complete JSON value and surrounding JSON
whitespace. It rejects trailing data, malformed escapes and unpaired
surrogates with `Err(invalid_json)`. The encoder emits compact text without
a final newline. Escaping and whitespace can change. `Number` is distinct
from `Text` and never passes through `f64`. Constructing a `Number` does
not validate its contents. Encoding it requires exactly one number with
no surrounding whitespace or the result is `Err(invalid_number)`.

Both directions use Go's `encoding/json/jsontext` token stream. Duplicate
object keys after escape decoding give `Err(duplicate_key)`. Keys use
exact spelling without Unicode normalization. At most 64 arrays and
objects may be open at once (`Err(too_deep)`). Count every value including
the root and containers, excluding member names. More than 65,536 values
or more than 1 MiB of input or output text gives `Err(too_large)`.
Invalid UTF-8 in the input text gives `Err(invalid_utf8)`. Convert to
application types explicitly by matching the relevant variants.

### Regular expressions

`std:regex` searches for the first leftmost match using Go's `regexp`
syntax and alternative order. The pattern, text and replacement are
`String` values. Use `^` and `$` to anchor a pattern to the whole text.

| Call | Success value inside `Result<_, String>` |
| --- | --- |
| `isMatch(pattern, text)` | `Bool` indicating whether a match exists |
| `captures(pattern, text)` | `Option<Array<Option<String>>>` with the full match followed by numbered groups, or `None` if there is no match |
| `replaceFirst(pattern, text, literal)` | `String` with one literal substitution, unchanged if there is no match |

```monkey
let re = import("std:regex")
let kanji = re.isMatch("^\\p{Han}+$", "言語")
let fields = re.captures("([0-9]+)(%)?()", "score=42")
let text = re.replaceFirst("[0-9]+", "42 and 7", "$1");
(kanji, fields, text)
// (Ok(true), Ok(Some([Some(42), Some(42), None, Some()])), Ok($1 and 7))
```

A group that did not participate is `None`. A group that matched zero
characters holds an empty string. A repeated group holds its last match.
A dollar sign in the replacement has no special meaning. Replacing the
first match requires a single search, even if many possible starts would
require scanning to the end of the text.

Matching uses Unicode code points without normalization. A dot matches
one code point except newline by default. `\w` and `\d` use ASCII classes.
Use a doubled backslash in a Monkey string for Unicode properties such
as `\\p{L}`. Malformed patterns, backreferences and lookaround produce
`Err(invalid_regex)`. Invalid UTF-8 produces `Err(invalid_utf8)`.

Patterns are limited to 2,048 bytes. Text, literal replacement and replaced text
are each limited to 1 MiB (`Err(too_large)`). Matching is linear in text
length for a fixed pattern. To bound compilation and matching work,
more than 16 capture groups, a pattern size above 2,048 units or a size
times (text bytes + 1) above 33,554,432 gives `Err(too_complex)`.
Count one unit per Go syntax tree node plus one per literal code point.
For counted repetition multiply the whole subtree cost by the larger of
the upper bound (if present) and the lower bound plus one. Each call
compiles its pattern independently.

### Dates and times

`std:time` distinguishes four record types. Supply the current instant
as data when needed. No operation reads a system clock, local timezone or
timezone database.

| Type | Meaning |
| --- | --- |
| `Date { year: i64, month: i64, day: i64 }` | Calendar day in the proleptic Gregorian calendar, years 1 through 9999 |
| `Instant { unixSeconds: i64 }` | Whole seconds from 1970-01-01T00:00:00Z, from -62135596800 through 253402300799 |
| `Duration { seconds: i64 }` | Signed elapsed seconds |
| `Timezone { minutes: i64 }` | Fixed offset east of UTC, from -1439 through 1439 minutes. `utc` is zero |

```monkey
let t = import("std:time")
fn delivery(text: String) -> Result<Tuple<String, String>, String> {
    let start = t.parseInstant(text)?
    let day = t.dateAt(start, t.utc)?
    let finish = t.add(start, t.Duration { seconds: 60 })?
    let local = t.Timezone { minutes: 540 }
    ok((t.formatDate(day)?, t.formatInstant(finish, local)?))
}
delivery("2024-03-01T00:00:00+09:00")
// Ok((2024-02-29, 2024-03-01T00:01:00+09:00))
```

Each operation returns `Result<T, String>`. Constructing a record sets its
fields directly. Operations check the fields they consume.

| Operation | Success type | Contract |
| --- | --- | --- |
| `parseDate(String)`, `formatDate(Date)` | `Date`, `String` | Exact `YYYY-MM-DD` with zero padding. Invalid days give `Err(invalid_date)` |
| `parseInstant(String)` | `Instant` | RFC 3339 whole seconds, uppercase `T`, mandatory `Z` or `±HH:MM`. Accept `+00:00`. Reject unknown offset `-00:00`, leap seconds, fractions and invalid fields with `Err(invalid_time)` |
| `formatInstant(Instant, Timezone)` | `String` | Use the supplied offset, emitting `Z` at zero. The original offset is not stored |
| `dateAt(Instant, Timezone)` | `Date` | Calendar day after applying the offset |
| `add(Instant, Duration)` | `Instant` | Check the result before performing the addition |
| `between(start: Instant, finish: Instant)` | `Duration` | Subtract start from finish, allowing negative durations |

Both UTC and the requested local year must stay in range. Out-of-range
instants and arithmetic return `Err(overflow)`. An invalid `Timezone`
argument gives `Err(invalid_offset)`. Both parsers reject inputs above
1 MiB with `Err(too_large)` and invalid UTF-8 with `Err(invalid_utf8)`.
There are no daylight-saving adjustments. See the
[offline HTTP example and host boundary](../design/stream-boundary.md#clock-and-http-decisions)
for decoding a captured release timestamp.

## Type inspection and explicit conversions

```monkey
type(1)          // "INTEGER"
type(1.0)        // "FLOAT"
int(-3.9)        // -3
int("0012")      // 12
float("1.25e2")  // 125.0
float(true)      // 1.0
string(1.0)      // "1.0"
string(false)    // "false"

// The numeric conversions also accept explicit destination type names.
i64(-3.9)        // -3
f64(true)        // 1.0
```

All four functions take exactly one argument. `type(value)` returns the
stable uppercase runtime type name (for example, `INTEGER`, `FLOAT`,
`BOOLEAN`, `STRING`, `ARRAY`, `HASHMAP`, `FUNCTION`, `BUILTIN`,
`RANGE`, `OPTION`, `RESULT`, `DEFINED`, or `UNIT`). It does not create type objects or perform
static type checking.

`int(value)` and `i64(value)` use the same signed 64-bit conversion.
`float(value)` and `f64(value)` use the same binary64 conversion. Both
spellings are supported, with identical range and rounding rules. Use
`int`, `float` or `string` when a function value is needed, for example
`["1", "2"].map(int)`. Numeric type names are not function values.

For text, replace the former `String(value)` conversion with `string(value)`.
Keep `String` in type annotations, as in `let label: String = string(42)`.
A user-defined function named `String` remains an ordinary function. If a
local binding shadows `string`, rename that binding before migrating calls.

| Input | `int(value)` / `i64(value)` | `float(value)` / `f64(value)` | `string(value)` |
|---|---|---|---|
| i64 | Same value | binary64 rounding (nearest, ties to even) | Signed decimal |
| f64 | Truncate toward zero; checked int64 bounds | Same finite value | Shortest round-tripping decimal, retaining Float syntax |
| Boolean | false → 0, true → 1 | false → 0.0, true → 1.0 | `"false"` or `"true"` |
| String | Signed decimal integer | Signed decimal number with optional fraction and exponent | Same string |
| Unit or other unsupported types | Runtime error | Runtime error | Runtime error |

Numeric strings use ASCII digits and an optional leading sign; leading
zeros are accepted and interpreted as decimal. `int("1.0")` and
`int("1e3")` are rejected, as are whitespace, hexadecimal notation,
underscores and empty strings. `float()` uses the decimal grammar
for source literals, also accepting integer text and an optional sign.
`.5`, `1.`, NaN and infinities are rejected. Overflow and invalid
conversions are runtime diagnostics, not Unit or None results. Float underflow and
signed zero follow the normal binary64 rules.

`string()` is scalar formatting, not general serialization; collections,
functions and Unit are not silently stringified.
These explicit conversions do not change implicit arithmetic, equality,
truthiness, hash-key or range rules. See [fixed-width numbers](fixed-numeric.md) for additional numeric widths and conversions.

## Scalar formatting

`value.format(spec)` returns a String. An empty specifier uses `string(value)`
on primitive integers, floats, Bool and String. This is the only built-in
format for Bool. A nonempty specifier ends with one of the following letters.

| Receiver | Letter | Result |
| --- | --- | --- |
| Integer of any supported width | `b`, `o`, `d`, `x`, `X` | Binary, octal, decimal or hexadecimal digits without a prefix. Negative values keep their minus sign. `X` uses uppercase letters. |
| f32, f64 | `f` | Fixed decimal with six fractional digits by default. `.2f` rounds to two digits, with ties to even. |
| String | `s` | The original text, optionally padded. |

A decimal minimum width (1–4096) comes before the optional precision
(a dot and one to three digits, 0–100, only for `f`). Values are right
aligned with spaces and never truncated. Width counts UTF-8 decoding units,
so a combining mark counts separately and a wide character counts once.
Prefix a numeric width with `0` to pad with zeros after the sign.
Formatting uses ASCII digits, a decimal point and no locale-specific grouping.

```monkey
let cost = 3.125;
let id = 42;
let label = "猫".format("3s");
print(f"{label} id={id:04x} cost={cost:.2f}") // "  猫 id=002a cost=3.12"
id.format("b") // "101010"
```

Checked primitive calls require a string literal. Invalid specifications and
incompatible types are diagnostics before execution. The unchecked interpreter
accepts a computed String and checks it at the call. Runtime failures are
diagnostics. No Result is returned. The SMT verifier does not model primitive
formatting.

[Interpolation](language-spec.md#1-source-tokens-and-syntax) uses ordinary
method dispatch. A user-defined type can interpret its own specification
with a method taking one String and returning String. An explicit interface
can carry the same signature through a generic bound or `dyn`. The method
owns the meaning of unsupported specifiers. It does not enable `string(value)`.

```monkey
struct Point { x: i64, y: i64 }
method Point.format(self, spec: String) -> String {
    if spec == "csv" { f"{self.x},{self.y}" }
    else { f"({self.x}, {self.y})" }
}
let p = Point{x: 2, y: 5};
f"{p} as CSV: {p:csv}" // "(2, 5) as CSV: 2,5"
```

## String functions

```monkey
"a,,b".split(",")           // ["a", "", "b"]
"日本🙂".split("")          // ["日", "本", "🙂"]
"猫と猫".replace("猫", "犬") // "犬と犬"
"  text  ".trim()             // "text"
"école".upper()               // "ÉCOLE"
"ÉCOLE".lower()               // "école"
```

All string functions are non-mutating, require exactly the documented number
of String arguments, and return runtime errors for invalid argument types or
arity. `s.split(sep)` retains empty fields; an empty separator splits into
UTF-8 decoding units, and `"".split("")` returns an empty array.
`s.replace(old, new)` replaces all non-overlapping matches. An empty
`old` inserts the replacement before, between and after decoding units.
`s.trim()` removes leading and trailing Unicode whitespace.
`s.upper()` and `s.lower()` use locale-independent simple Unicode case
mapping; they do not implement locale-specific or
multi-code-point case mappings. No normalization is performed.

### String predicates

```monkey
let files = ["src/main.mk", "src/test.txt", "docs/main.mk"];
files.filter(fn(path) {
    path.startsWith("src/") && path.endsWith(".mk") && path.contains("main")
}) // [src/main.mk]
```

Each predicate takes one String and returns Bool. The interpreter evaluates
the receiver and then the argument once. Matching uses exact, case-sensitive
bytes without Unicode normalization. An empty search string always matches.
Prefix and suffix checks compare at most the argument length in bytes.
Substring search scans the original string without building a split array.
Wrong argument types and arity produce diagnostics.

## Collection functions

```monkey
let a = [3, 1, 2];
a.map(fn(x) { x * 2 });         // [6, 2, 4]
["10", "20"].map(int)            // [10, 20]
a.filter(fn(x) { x > 1 })       // [3, 2]
a.sort()                          // [1, 2, 3]
a.sort(fn(x, y) { x > y })      // [3, 2, 1]
a.reverse()                       // [2, 1, 3]
a                                // [3, 1, 2]
{"b": 2, "a": 1}.keys()           // [a, b]
{"b": 2, "a": 1}.values()         // [1, 2]
{"b": 2, "a": 1}.len();           // 2
{"b": 2, "a": 1}.entries()        // [(a, 1), (b, 2)]
```

`map`, `filter`, `sort`, `reverse`, `keys`, `values` and `entries` return fresh
arrays for the Array and HashMap receivers above, including empty results. They do not
mutate the input container or deep-copy its elements. Map and filter call
their callback once per element, in input order. In typed execution the
builtin conversion callbacks int, float and string use the known element
type, provided that the direct conversion from that type is supported.
An explicit eager function annotation can also choose a conversion signature:
`let f: fn(String) -> i64 = int`. No uncontextualized overloaded value
or new implicit numeric conversion is introduced. Callbacks receive evaluated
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
mixtures require a comparator. `arr.sort(fn(a, b) { ... })` takes a two-argument
Boolean predicate returning true when a must precede b. It must define a
strict weak order; consistency is the caller's responsibility. Equal elements
retain input order. Sorting takes O(n log n) comparisons and O(n) auxiliary
storage and stops immediately on a callback diagnostic.

HashMap.len() returns the number of distinct keys in constant time, without
sorting or materializing a key array.
Use [contains, remove and merge](hashmap-order.md#membership-removal-and-merging)
to test a key, drop a key or combine two tables.
`entries()` returns an array of (key, value) tuples in one traversal after
sorting the keys. Use `for (key, value) in table.entries() { print(key, value) }`
to process both together. All three projections use the same deterministic order: Boolean (false then true),
Integer (exact mathematical ascending order across signed and unsigned widths,
including 128-bit keys), String (lexicographic). Within each kind, primitive
keys precede nominal keys, which are grouped by [declaration identity](hashmap-order.md).
This is canonical order,
not insertion order; it does not change hash literal evaluation or the
existing hash display. The same unmodified hash produces corresponding key
and value arrays.

## Standard input

Use [inputStream()](../design/stream-boundary.md) for a one-shot pipeline.
The older spelling `input_stream()` remains available.
For incremental reads, `Stream<T>.use` takes a callback of type
`fn(Stream<T>) -> Result<U, String>`. It releases the input when the
callback finishes, even on early return or an error. A callback failure
takes priority over a close failure. See [scoped reads](../design/stream-boundary.md#scoped-reads).

```monkey
let size = inputStream().use(fn(lines) {
    let first = lines.next()?
    ok(first.unwrapOr("").len())
});
(size, input()) // (Ok(6), Ok(None)) with a single line "Monkey"
```

A stream opened with `next()` alone reserves input until termination or explicit close.
Competing reads return Err(stream_busy) before writing a prompt. Cancelling
a host-owned reader returns Err(cancelled).

`input()` and `input("prompt")` read one line from the session's input.
The optional prompt is written without a newline to the same output as
`print`, before reading. The return value is a Result containing an Option:
`Ok(Some(line))` for a line, `Ok(None)` for EOF, or `Err(code)` for failure.

```monkey
let response = input("Name: ");
if response.isOk() {
    let line = response.unwrapOr(Option.None);
    if line.isSome() {
        print("Hello, " + line.unwrapOr(""));
    }
} else {
    print(response.errorValue());
}
```

LF and CRLF delimiters are removed; a final unterminated line is accepted
(a final CR is removed). Empty lines are Some(""),
not EOF. Invalid UTF-8 returns Err(invalid_utf8); unavailable input returns
Err(input_unavailable). Reader errors, oversized lines (scanner buffer limit
1 MiB including delimiter), and prompt write failures return Err(io_error).
A reader/scanner failure is terminal for that stream. Invalid argument type
or arity is a runtime diagnostic, not a Result. 

CLI scripts receive standard input. REPL source collection and program
input consume the same buffered line stream sequentially: while a program
calls input, the next line is data, even if it spells exit. Only the REPL
source collector recognizes exit and multiline syntax.

## Host callbacks

Checked programs can call a function supplied by the embedding application.
`std:host.callI64(name: String, value: i64) -> Result<i64, String>`
evaluates its arguments once in order and calls the host synchronously.

```monkey
let host = import("std:host")
host.callI64("next", 41) // Err(permission_denied) in the CLI
```

The [Go host](typed-execution.md#embedding-in-go) supplies the dispatcher
for one execution session. All modules in that session can use it. Without
a dispatcher the result is `Err(permission_denied)`. A missing name or a
failed call returns `Err(callback_failed)`. Monkey never loads a native
library or looks up symbols by itself. Type checking, compilation and SMT
verification never invoke the dispatcher. Arbitrary host behavior cannot
be verified by the SMT backend.

## File access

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
let data = readFile("input.txt"); // Ok(text) or Err(code)
if data.isOk() {
    print(data.unwrapOr(""));
} else {
    print(data.errorValue().unwrapOr("unknown"));
}
writeFile("output.txt", "日本"); // Ok(6) with write grant
```

The older spellings `read_file` and `write_file` remain available.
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
The root confines path resolution, including symlink traversal. The host
checks the file type before opening an existing path and again on the
open handle before reading or truncating. Unix opens use nonblocking mode
so a named pipe cannot wait for a peer. Grant a dedicated, trusted directory.
The grant does not isolate hard links, mount points, host devices or total
resource use across calls. Keep those entries and untrusted writers outside
the granted tree.

### Binary files

In checked code, import `std:fs` for arbitrary bytes. Use the same file
grants as for text. Importing the module by itself grants no file access.
A module root is independent of data access.

```monkey
let fs = import("std:fs")
let bytes = import("std:bytes")
fn checksum(path: String) -> Result<String, String> {
    bytes.sha256(fs.readBytes(path)?)
}
checksum("image.bin")
```

- `readBytes(path: String) -> Result<Array<u8>, String>` returns an independent
  array with no UTF-8 or newline conversion. An empty file yields `Ok([])`.
- `writeBytes(path: String, data: Array<u8>) -> Result<i64, String>` replaces
  the file with the supplied bytes and returns the byte count on success.
  For example, `fs.writeBytes("word.bin", bytes.u32BE(42))` writes four bytes.

Both operations accept at most 1 MiB per call, matching [byte conversion](#bytes-and-checksums).
Larger arrays fail before opening the destination. Reads check one extra
byte to detect overflow and never return a truncated prefix. Binary I/O uses
the same path rules and failure codes as text except for `invalid_utf8`.

For both text and binary output, opening, truncating, writing and closing
can fail. After truncation an error may leave an empty or partial file.
An error from close after writing may leave the full contents on disk.
A failed write reports an error code, with no promise of rollback or
safe retry. A read or write error takes priority over a close failure.
These calls are synchronous. Hosts requiring cancellation while waiting
for input can give the session an interruptible
[owned line reader](../design/stream-boundary.md#embedding).

## Other built-in functions

| Function | Behavior |
| --- | --- |
| `print(...)` | Write values to standard output; return Unit. |
| `args()` | Return the source file's command-line arguments as strings. |
| `range(end)`, `range(start, end)`, `range(start, end, step)` | Lazy integer range; end is exclusive and step must be nonzero. |
| `Option.Some(value)`, `Option.None` | Construct an Option. |
| `Result.Ok(value)`, `Result.Err(value)` | Construct a Result. |
| `import(path)` | Load a source module; see [module loading](language-spec.md#8-module-loading). |

```monkey
print("Hello", 42);
for i in range(3) { print(i); }
```

See [pattern matching](pattern-matching.md), [failure propagation](failure-propagation.md),
and [shared state](ref-types.md) for examples.

The default short constructors `some(value)`, `none()`, `ok(value)` and
`err(value)` are equivalent to the qualified Option/Result constructors.
They are ordinary prelude functions; qualified construction does not
resolve through a shadowing local binding of a short constructor name.

For recoverable numeric text conversion use the destination type's `parse` operation, such as `i64.parse(text)` or `u128.parse(text)`. See [fixed-width numeric values](fixed-numeric.md#recoverable-decimal-parsing).
