# Fixed-width numeric values

The interpreter supports the complete conventional integer width set:
i8, i16, i32, i64, i128, u8, u16, u32, u64 and u128, plus f32 and f64.
Defaults remain i64 and f64. Integer ranges are -2^(N-1) through
2^(N-1)-1 for signed N-bit types and 0 through 2^N-1 for unsigned types.
There is no arbitrary-precision source integer type and no suffix grammar.

```monkey
let byte: u8 = 255;
let word: u64 = 18446744073709551615;
let minimum: i128 = -170141183460469231731687303715884105728;
let maximum: u128 = 340282366920938463463374607431768211455;
let ratio: f32 = 0.1;

let next = u128("18446744073709551616");
let values: Array[f32] = [1, 2.5, 3];
```

## Literals and conversions

Unannotated integer and decimal literals retain i64/f64. Source integer
magnitudes up to 128 bits can be parsed without truncation; a magnitude
outside i64 needs a supported expected type. The whole unary-minus
literal is checked, including signed minima. Unannotated -2^63 is i64.
Explicit scalar conversions, numeric comparisons with a typed counterpart,
and literal patterns can select an exact wider representation for a
large integer literal. A literal beyond 128 bits is a syntax error;
there is no implicit arbitrary-precision fallback.

Integer literals accept `0x`/`0X` (hexadecimal), `0b`/`0B` (binary)
and `0o`/`0O` (octal). Only the decimal integer `0` may start with zero
without a prefix. To migrate old octal literals, write `0o52` for `052`
or `0_52` and `-0o10` for `-010`. These retain the values 42 and −8.
A single `_` may separate digits or immediately follow an explicit radix
prefix, as in `1_000` and `0x_FF`.
Decimal floating literals accept separators between digits, including in
exponents. Invalid digits, missing digits, repeated or trailing underscores
are rejected. These spellings select the same numeric value and checked
width as decimal literals, not a new type. String conversions and `.parse()`
remain decimal-only; hexadecimal floating-point literals are not supported.

```monkey
let mask: u32 = 0xFF00;
let flags: u8 = 0b1010_0101;
let count = 1_000_000;
let max: u128 = 0xffff_ffff_ffff_ffff_ffff_ffff_ffff_ffff;
let ratio: f32 = 1_2.5e-1;
```

An expected integer width accepts an integer literal only within range.
An integer literal fits a float width only if exactly representable.
A decimal literal in an f32 context is parsed directly to binary32,
with nearest-even rounding, subnormals and signed zero. Overflow to
infinity is rejected; underflow to a finite rounded value or zero is
allowed. Literal fitting also applies to arguments, returns, array/matrix
elements, fields, enum payloads and integer HashMap keys. A literal in
an arithmetic operation with a known non-default operand may fit that
operand's width. Computed expressions and variables do not change width
implicitly, including widening.

Use the destination type name directly: Type(value) for every supported
numeric width and String(value) for scalar formatting. The standard
functions int(value), float(value) and string(value) are equivalent to
i64(value), f64(value) and String(value), respectively. Inputs may be supported integers/floats, Bool or decimal
String. Integer conversions truncate finite floats toward zero and
check the target range. Decimal integer strings require integer syntax.
f32 conversions round to nearest even and reject nonfinite results;
decimal text is parsed directly. i64(), f64() and String() accept all
implemented widths, retaining their existing targets. i64() rejects
values outside i64. Closed scalar aliases can also name conversion targets
in checked source. A bare type name is not a first-class function value. Positional indices and range() still require i64.

## Arithmetic and equality

Same-width arithmetic returns the same width. Integer +, -, *, / and %
are checked: overflow, unsigned underflow, division or modulo by zero
are diagnostics. Division truncates toward zero and remainder has the
dividend's sign. Negation is defined only for signed integers and floats.
f32 rounds each operation to binary32, rejecting nonfinite results and
division by zero. Mixed-width arithmetic requires explicit conversion
except for the existing i64/f64 rule. Comparisons and equality compare
represented numeric values exactly across widths. In particular, u128's
maximum is strictly less than the f64 representation of 2^128, and f32
0.1 is not equal to f64 0.1. Literal patterns use the same comparison;
out-of-domain patterns are incompatible. Numeric match coverage continues
to require a catch-all for open domains.

Integer keys are hashable; equal integer values share a key identity
across widths, including values outside signed i64. Large integer keys
retain the entire canonical value, not a truncated low word. Floating
values remain unhashable. Default numeric sorting uses exact comparison.
type() retains INTEGER/FLOAT for i64/f64 and reports the uppercase width
name for other numeric runtime objects.

Constant evaluation uses the same literal fitting and operators, preserving
numeric width. Primitive-only conversion calls are not permitted in constant
expressions; checked defined-type construction and immediate-base unwrapping
are supported. The available floating-point widths are f32 and f64.

## Bit operations

```monkey
let mask: u32 = 0xFF00;
let high = mask >> 8; // u32, 255
let mut flags: u8 = ~0;
flags &= 0b1111;
flags <<= 3; // 120
```

`&`, `|`, `^` and prefix `~` operate on exactly N bits in two's complement.
Both operands, including the count of `<<` and `>>`, must have the same
integer type, including width, signedness and independent type identity.
Results retain that type. In checked execution an integer literal or a
tree of bit operations on integer literals can take its type from the
other operand or the expected result. Each literal must fit before any
operation. Without context the default is i64. No computed value or
variable is implicitly narrowed or widened.

The count must be in [0, N). Signed right shift fills with the sign bit
(`-3 >> 1` is -2). Unsigned right shift fills with zeros. Left shift
multiplies by 2 to the power of the count. Overflow is an error, including
a change of sign. Invalid counts and overflow fail during constant folding
for constants, and at the operator during execution otherwise.
`&=`, `|=`, `^=`, `<<=` and `>>=` capture the mutable target and its old
value once before the right operand, as for `%=`. See the
[precedence table](language-spec.md#2-evaluation-and-operators).

## Recoverable decimal parsing

```monkey
i64.parse("42") // Ok(42)
i64.parse("bad") // Err(invalid_syntax)
u8.parse("256") // Err(overflow)
u128.parse("18446744073709551616") // Ok(18446744073709551616)
f32.parse("1.25") // Ok(1.25)
```

Every implemented primitive integer width and f32/f64 has the associated
operation `T.parse(text: String) -> Result[T, String]`. It uses the same
decimal grammar, signedness, range checks, round-to-nearest-even floating
conversion and signed-zero/underflow behavior as the strict conversions.
The complete string must match the grammar; malformed text returns
`Err("invalid_syntax")` even if a prefix could overflow. A syntactically
valid but out-of-range value returns `Err("overflow")`. Nonfinite spellings,
whitespace, underscores, hexadecimal and non-ASCII digits are not accepted.
Underflow follows the existing floating conversion rule, including rounded
signed zero. Integer overflow never wraps.

A wrong argument type or count is a diagnostic, not a recoverable
parsing failure. Existing `int`, `float`, and `T(value)` remain strict
and retain their diagnostics. Primitive type names work in ordinary and
typed execution; transparent aliases (including exported module aliases)
require static checking. Independent numeric types, including chains of independent numeric types,
provide the same member in typed execution. Parsing first validates and
converts to the primitive numeric base, then wraps all nominal layers.
For example, `type Score = u8; Score.parse("42")` returns `Ok(Score(42))`. The associated member is also a first-class eager callable with type
`fn(String)->Result[T,String]`: `let parse=i64.parse; parse("42")` or
`["1","bad"].map(i64.parse)`. It does not add a free-function alias or
String.parseInt/parseFloat.
The VM uses the checked numeric descriptor for both direct calls and
function values. Verification can evaluate a direct parse of a string
literal with the same grammar, range checks and rounding. Symbolic
numeric parsing remains unsupported.
