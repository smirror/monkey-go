# Unified member access and qualification

## Dot syntax

Use one member separator, the dot. Do not introduce a different operator
for types, modules, namespaces, static members, or instances. The syntax
does not determine evaluation semantics: name resolution and the receiver
type determine the operation. Prefer one public spelling for each data
operation; do not add free-function aliases for receiver methods.

```monkey
enum Event { Idle, Move(i64, i64) }
let event = Event.Move(20, 22);
match event {
    Event.Idle => 0,
    Event.Move(x, y) => x + y,
};

struct Point { x: i64, y: i64 }
let point = new Point { x: 1, y: 2 };
point.x;
[3, 1, 2].sort().get(0);
```

## Resolution

- In expression position, a bare identifier before the dot is resolved
  against the visible value and type namespaces. If it names only a value,
  use its existing field/method rules. If it names only a type (including
  an alias or implemented built-in type name), resolve a type member
  statically. If it names both, reject the expression as ambiguous. Do not
  choose based on capitalization, the spelling of the member, or a
  fallback search after an operation fails.
- Type and value declarations may still share a spelling. Ordinary value
  expressions and type annotations use their respective namespaces.
  Rename one binding/type to resolve an ambiguous member expression.
- A non-identifier receiver is an ordinary value expression. Type names
  are not runtime values. A type-qualified construction does not evaluate
  a receiver; its payload arguments are evaluated exactly once, left to
  right. A value member call evaluates its receiver once before arguments.
  The selected callable signature determines eager versus by-name arguments;
  an unrelated method or intrinsic name does not change a record field's
  evaluation convention.
- In a pattern, a qualified variant always uses the type namespace:
  runtime value access is not pattern syntax. The qualifier and tag must
  resolve to the nominal declaration. Payload patterns are checked normally.
- Type members are not writable storage. Instance updates retain existing
  mutable-root and value semantics. No implicit Ref dereference.

For example, `enum E { A }; let E = [1]; E.A` and `E.len()` are
ambiguous expressions in that scope, whereas `E` alone is the value
and `let x: E = ...` uses the type namespace. A type alias can qualify
the same enum. The parser has no uppercase/lowercase naming heuristic.

The Rust-style `::` separator is not accepted. Instance methods use the
same dot syntax; see [user-defined methods](user-methods.md).
Scalar conversions use the destination type name directly, such as
`i32(value)`, `u128(value)`, `f32(value)`, `i64(value)`, and `String(value)`.
The standard lowercase conversion functions `int(value)`, `float(value)`
and `string(value)` are equivalent to `i64(value)`, `f64(value)` and
`String(value)`, respectively.
A bare call first resolves ordinary lexical value bindings; when there is
no visible value, a scalar type name or closed scalar alias names a conversion.
Type-qualified `.from(...)` is not a scalar conversion form.

Interface-constrained generic receivers use the same member-call syntax
as concrete receivers. See [interface constraints](interface-constraints.md).

A concrete generic enum application can also qualify a member, as in
`Choice[i64].Value(42)`. A bracketed value subscript retains its ordinary
meaning when the qualifier is a value, not a declared type.

Checked module namespaces also use the same dot grammar, e.g. `math.add(1, 2)`.
They expose only statically named exports and have no writable fields.
See [typed modules](typed-modules.md).

Module-qualified type names such as `lib.Point` can appear in annotations,
record construction and enum patterns. `lib.Event.Value(x)` uses a public
exported enum, not a runtime record field; an exported type name alone is
not a value. See [typed modules](typed-modules.md).

Numeric types also expose the associated operation `i64.parse("42")` and
the corresponding operation on all supported numeric widths. These return
Result rather than raising input-conversion diagnostics; transparent scalar
aliases preserve this type member. The same type qualifier resolution is
used for exported module types, enum constructors and associated numeric
operations. A user enum variant named parse is still its own constructor.
See [recoverable decimal parsing](fixed-numeric.md#recoverable-decimal-parsing).

## User-defined associated functions and constants

In checked code, a locally declared closed nominal type may own an eager,
monomorphic or generic associated function or a folded constant. Declarations are
at the top level and become available in declaration order.

```monkey
struct Point { x: i64, y: i64 }
fn Point.origin() -> Point { new Point { x: 0, y: 0 } }
const Point.DEFAULT_X: i64 = 6 * 7;
let make = Point.origin;
make();
Point.DEFAULT_X;
```

The qualifier is statically resolved; no value receiver is evaluated or
passed. Functions may be used as callable values. Transparent aliases
share the same nominal member table. Instance methods are independent.
A duplicate associated name, an enum variant collision, or a collision
with the numeric parse operation is rejected. Constants are immutable
and folded using the ordinary constant declaration rules.

This initial implementation does not export associated declarations from
modules, support open generic owners or generic/lazy associated functions,
or permit a qualified associated constant inside another constant initializer.
The interpreter is supported; compiler and SMT coverage remain separate.
