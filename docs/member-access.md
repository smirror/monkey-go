# Unified member access and qualification

## Design rule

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
- In a pattern, a qualified variant always uses the type namespace:
  runtime value access is not pattern syntax. The qualifier and tag must
  resolve to the nominal declaration. Payload patterns are checked normally.
- Type members are not writable storage. Instance updates retain existing
  mutable-root and value semantics. No implicit Ref dereference.

For example, `enum E { A }; let E = [1]; E.A` and `E.len()` are
ambiguous expressions in that scope, whereas `E` alone is the value
and `let x: E = ...` uses the type namespace. A type alias can qualify
the same enum. The parser has no uppercase/lowercase naming heuristic.

## Future extensions

User-defined methods (#268) use the same rule, e.g. `point.distance()`.
See [user-defined methods](user-methods.md). Associated functions and
constants, and typed modules (#271), will follow the same rule. Possible
future spellings are `Point.new(1, 2)`, `i64.MAX`, and `math.sqrt(2)`.
These three are design examples, not implemented features. Existing `new Point { ... }` and dynamic import behavior
remain unchanged until their own language changes. No class inheritance,
implicit namespace conversions, overload search, or new qualification
operator is required by this decision.

The Rust-style double colon is not accepted. Constructors with payloads
are ordinary member calls at the syntax level; the checker lowers the
resolved Enum operation for the interpreter. Existing Option/Result
factories and ordinary functions remain functions. Generic type member
syntax and module/type lookup through nested namespaces will be specified
when those features are implemented, using the dot rather than a new
separator.

Non-default numeric widths added in #267 use the associated conversion
member Type.from(value), e.g. `i32.from(value)`, `u128.from(value)`,
or `f32.from(value)`. These are checked type-member calls with no runtime
receiver. Legacy int()/float() conversions for default widths remain.

Interface-constrained generic receivers use the same member-call syntax
as concrete receivers, with no additional operator. See
[interface constraints](interface-constraints.md).
