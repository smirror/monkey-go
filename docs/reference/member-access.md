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
let point = Point { x: 1, y: 2 };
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
  mutable-root and value semantics.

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
`Choice<i64>.Value(42)`. A bracketed value subscript retains its ordinary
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

## Inherent implementations

A top-level `impl Type { ... }` declares operations belonging to a previously
declared local nominal type. It does not register an interface conformance.
Like interface implementations, function definitions omit a redundant
`fn` or `method` keyword. Only an unannotated first parameter of `self`
or `mut self` defines an instance method. Other functions are associated
functions.
A `const` declaration defines a folded associated constant.

```monkey
struct Point { x: i64, y: i64 }
impl Point {
    origin() -> Point { Point { x: 0, y: 0 } }
    const DEFAULT_X: i64 = 6 * 7;
    sum(self) -> i64 { self.x + self.y }
}
let make = Point.origin;
make().sum();
Point.DEFAULT_X;
```

In an inherent `impl Point`, adding a type to `self` changes how callers
pass the first argument. For a value `p: Point`, choose the declaration
that matches the intended call.

| Declaration | Call | Meaning |
| --- | --- | --- |
| `get(self) { self.x }` | `p.get()` | Instance method |
| `get(self: Point) { self.x }` | `Point.get(p)` | Associated function with a warning |
| `get(point: Point) { point.x }` | `Point.get(p)` | Associated function with an explicit argument |

`check --types` and the language server warn on a typed first `self`,
including `mut self: Point`. Renaming that parameter and its uses preserves
the associated call. To switch to an instance method, use `self` or
`mut self` without a type annotation and update the calls.
Standalone `method` declarations, interface signatures and interface
implementations require an unannotated receiver.

The block is declaration-ordered and evaluates to Unit. Its members belong
to the nominal declaration, not a separate runtime scope. Associated calls
do not evaluate or pass a receiver. Functions can be used as callable
values. Transparent aliases can qualify members of the same type, but
cannot own an inherent impl. Duplicate associated names, enum variant
collisions and collisions with the numeric parse operation are rejected.
Instance methods remain a separate member category.

The owner must be its bare declared name; all nominal type parameters
are inherited automatically, in their declaration order.

```monkey
struct Box<T> { value: T }
impl Box {
    of(value: T) -> Box<T> { Box<T> { value: value } }
    get(self) -> T { self.value }
}
Box.of(42).get();
Box<i64>.of(42).get();

alias Wrapped<T> = Box<T>;
Wrapped<i64>.of(42).get();
```

The checker normalizes inherited parameters using the accepted nominal
descriptor or a preceding source declaration. Member-local generic
parameters are allowed and cannot shadow inherited ones. An inherited parameter can occur only
in the body. When the signature omits any owner parameter, select the
owner explicitly, as in `Box<i64>.size()`. A transparent alias fixing
the owner also works. Otherwise ordinary inference remains available.
Function-local binders must occur in the signature. A value such as
`let f=Box<i64>.apply` retains any function-local binders. Inherent implementations do not introduce
conditional or specialized owner syntax: `impl<T> Box<T> { ... }` and
`impl Box<i64> { ... }` are not accepted. Existing explicit interface
implementations and standalone instance methods retain their syntax.

Exporting a nominal type or a generic family from a checked module also
exports its associated members. The defining closure and the original
nominal identity are preserved on re-export. Runtime registration shares
the module initialization transaction. The checker verifies an associated
constant for every owner argument. A closed constant such as
`const LIMIT:i64=42` also permits the bare qualifier `Box.LIMIT`.
An owner-dependent type requires a full application such as
`Box<String>.EMPTY`.
Associated functions accept ordinary by-name parameters, for example
`choose(lazy value:i64)->i64 { value }`. Their checked callable modes
apply equally to direct, generic, imported and first-class calls. Each
use evaluates the argument afresh in its captured caller environment;
unused arguments are not evaluated. Instance methods remain eager.
Previously folded local associated constants may be referenced from constant
initializers (including those of subsequent associated constants). See
[compile-time constants](constants.md#associated-constant-references).
Public imported associated constants may also be referenced from constant
initializers using the checked dependency snapshot. The interpreter and
VM preserve owner arguments across module boundaries and REPL submissions.
For the proof subset, see [verification](verification.md#concrete-generic-calls).

```monkey
struct Box<T> { value:T }
impl Box {
    const EMPTY:Array<T> = [];
    size()->i64 { Box<T>.EMPTY.len() }
    apply<U>(x:U)->U { x }
}
let f = Box<i64>.apply;
(Box<String>.size(), f(true), f(42))
```

Choose the declaration by what it applies to:

- Use `impl Box { ... }` to group members that apply to every `Box<T>`.
  The block inherits `T`; do not repeat the type parameter list.
- Use a standalone `method Box<i64>.get(self)` for an instance method
  on a specific receiver. `method<T> Box<T>.get(self)` is also valid
  when the method applies to the entire family.
- Use `impl Box: Reader` to register conformance for every `Box<T>`,
  `impl<T: Reader> Box<T>: Reader` to require a constraint, or
  `impl Box<i64>: Reader` for one specialization. Declaring a method
  with the same name does not itself register conformance.

An explicitly applied generic transparent alias may qualify associated
members of its nominal target, including reordered or fixed owner type
arguments. For example, `alias Flip<A,B> = Pair<B,A>` uses the instantiated
Pair argument order, not the alias binder order. A generic alias requires its
explicit type arguments; bare alias inference is not introduced. Exporting
such an alias makes the target's associated members accessible through the
alias, without exporting the original type name or unrelated members. A
non-nominal alias or an alias whose target is only a type parameter does not
publish a nominal owner. Re-export retains the defining member identity.
