# Fixed-width numeric values (#267)

The initial interpreter widths are i64 (default integer), f64 (default
float), i32, u8, u32 and f32. i32 is useful for signed external data,
u8 for bytes, u32 for unsigned 32-bit data, and f32 for binary32 numerical
semantics. i8/i16/u16/u64 and wider or smaller float/integer widths remain
unimplemented until needed. No suffix grammar is added.

```monkey
let count: i32 = -2147483648;
let byte: u8 = 255;
let word: u32 = 4294967295;
let ratio: f32 = 0.1;
let values: Array[f32] = [1, 2.5, 3];

let next = i32.from(42);
let rounded = f32.from(16777217);
```

## Literals and conversions

Unannotated integer and decimal literals retain i64/f64. An expected
integer width accepts an integer literal (including unary-minus literal)
only within range. An integer literal fits a float width only if exactly
representable. A decimal literal in an f32 context is parsed directly
to binary32 using nearest-even rounding, including subnormals and signed
zero. Overflow to infinity is rejected; underflow to a finite rounded
value or zero is allowed. The same literal fitting applies to arguments,
returns, array/matrix elements, fields, enum payloads, and narrow
HashMap keys. A literal in an arithmetic operation with a known narrow
operand may fit that operand's width. Computed expressions and variables
do not change width implicitly, including widening.

Use Type.from(value) for an explicit narrow conversion, consistent with
dot qualification. It accepts supported integers/floats, Bool and decimal
String inputs. Integer conversions truncate finite floats toward zero and
then check range; negative values outside unsigned range fail. Decimal
integer strings require integer syntax. f32 conversions round to nearest
even, reject nonfinite results, and parse decimal text directly. int(),
float() and string() accept the new types, retaining the existing default
targets. There are no duplicate free-function spellings for the narrow
conversions. Positional indices and range() still require i64; explicit
int() converts a narrow integer if needed.

## Arithmetic and equality

Same-width arithmetic returns the same width. Narrow integer +, -, *, /
and % use checked arithmetic: overflow, unsigned underflow, division or
modulo by zero are diagnostics. Division truncates toward zero, remainder
has the dividend's sign, and negation is defined only for signed integers
and floats. f32 arithmetic rounds each operation to binary32; nonfinite
results and division by zero fail. Mixed-width arithmetic requires
explicit conversion except for the existing i64/f64 mixed-arithmetic
rule. Comparisons and equality compare represented numeric values
exactly across widths without rounding operands to a common lower
precision. In particular, an f32 representation of 0.1 is not equal to
the f64 representation of 0.1. Literal patterns use this same exact
comparison; a pattern outside the subject width is incompatible.
Numeric match coverage still requires a catch-all for open domains.

Integer keys remain hashable and equal integer values share a hash
identity across widths. Floating values remain unhashable. Default
numeric sorting uses exact comparison. Type annotations distinguish
widths; type() retains the legacy INTEGER/FLOAT tags for i64/f64 and
reports I32/U8/U32/F32 for the new runtime objects.

The constant evaluator uses the same checked literal fitting and
operators. Folded constants preserve width; calls are not enabled
inside const by this change. Interpreter storage is still boxed:
adding width semantics does not imply compact numeric arrays, FFI,
or GPU support. The existing compiler rejects narrow values until
bytecode/runtime representation support is added; no VM instructions
are changed in this slice.
