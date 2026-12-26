# Nominal enums and tagged sums

```monkey
enum Event {
    Idle,
    Move(i64, i64),
    Text(String),
}

let event = Event.Move(20, 22);
let answer = match event {
    Event.Idle => 0,
    Event.Move(x, y) => x + y,
    Event.Text(s) => s.len(),
};
```

A declaration defines a nominal type or a generic nominal family, distinct
from a Struct, integer, and every other enum declaration. Variants are named, and their
payloads are ordered zero or more closed types.
Both zero-payload variants with or without empty parentheses are accepted;
the canonical display omits empty parentheses. Declaration and pattern
payload lists allow a trailing comma; construction follows ordinary call
argument syntax. Non-generic recursive declarations and forward references
within a consecutive declaration group are supported; see
[recursive nominal types](type-declarations.md#recursive-nominal-types).
Explicit integer discriminants remain unsupported. Recursive generic enums may reference
other members of their declaration group, subject to the [finite layout
rules](type-declarations.md#recursive-generic-declarations) for recursive type arguments.

Qualified construction uses `Type.Variant`, sharing ordinary member/call
syntax rather than a separate Enum operator. No global constructor binding,
first-class variant function or implicit integer conversion is introduced.
A type alias may qualify a variant of the same declaration. Type annotations
are in the existing separate type namespace. Payload arguments evaluate
exactly once, left to right, and use the declared contextual types.
A payload evaluation exit propagates without constructing the enum.

Generic enum applications include every type argument in their identity:

```monkey
enum Choice<T> { Empty, Value(T) }
let a = Choice<i64>.Value(42);
let b = Choice.Value("text");
let c: Choice<i64> = Choice.Empty;
match a {
    Choice<i64>.Empty => 0,
    Choice<i64>.Value(x) => x,
}
```

Type arguments may be explicit or inferred from a payload or expected type.
A payload-free variant without contextual or explicit type arguments is
ambiguous. Generic enum patterns require an explicit application or closed
alias. An open qualifier such as `Choice<T>` is supported inside a
generic function: checked specialization resolves its concrete identity
before pattern matching.

The value owns an immutable payload and nominal layout; assignment of
another variant to a mutable binding of the same enum type is allowed.
Equality compares nominal layout, tag and payloads structurally. Enum values are not hash keys. `type(value)` reports
ENUM. Payloads are accessed by patterns, not fields or positional indexing.
Existing Option and Result syntax and runtime objects are unchanged.

`match` validates the qualified type, tag, and payload arity before checking
coverage. Each payload position is recursively matched and typed. All
inhabited variants must be covered; literal restrictions within a variant
must also be exhaustive. Wildcards and binding patterns cover all remaining
possibilities. 

Type declarations are direct top-level statements. Like Struct declarations,
they commit only after successful whole-submission checking and remain
available across typed REPL inputs. Unchecked declarations and patterns
are rejected; an unchecked member expression cannot resolve a type name
as a runtime receiver. 

See [member access and qualification](member-access.md) for the shared dot
syntax and ambiguity rule.

Enum values support user-defined instance methods via the same
[method declaration syntax](user-methods.md) as structs.
