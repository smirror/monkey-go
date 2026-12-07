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
numeric width. Explicit conversion calls are not permitted in constant
expressions. The available floating-point widths are f32 and f64.
